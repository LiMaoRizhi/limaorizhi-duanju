package services

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"time"

	"duanjuhouduan/database"
	"duanjuhouduan/models"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// NormalizePagination 统一分页兜底:page<1→1, size 越界→20, 上限 100
// 供 controller 和 service 层共用，消除重复逻辑
func NormalizePagination(page, size int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	return page, size
}

// ========== 自定义业务错误类型 ==========

// BusinessError 可安全返回给用户的业务错误
// 用 errors.As 判断，替代脆弱的字符串匹配
type BusinessError struct {
	msg string
}

func (e *BusinessError) Error() string { return e.msg }

func NewBusinessError(msg string) *BusinessError {
	return &BusinessError{msg: msg}
}

// IsBusinessError 判断是否为可安全返回给用户的业务错误
func IsBusinessError(err error) bool {
	var be *BusinessError
	return errors.As(err, &be)
}

// ========== 密码策略校验 ==========

// ValidatePasswordComplexity 校验密码复杂度
// 要求：长度>=8，至少包含字母和数字
func ValidatePasswordComplexity(password string) error {
	if len(password) < 8 {
		return NewBusinessError("密码至少 8 位")
	}
	hasLetter := false
	hasDigit := false
	for _, ch := range password {
		switch {
		case (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z'):
			hasLetter = true
		case ch >= '0' && ch <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return NewBusinessError("密码必须包含字母和数字")
	}
	return nil
}

// ErrNoFieldsToUpdate 空更新错误，controller 层据此返回 400
var ErrNoFieldsToUpdate = errors.New("no fields to update")

// isDuplicateKeyErr 判断是否为唯一索引冲突错误（PostgreSQL SQLSTATE 23505）
// 使用 pgconn.PgError 的 Code 字段精确判断，不再依赖脆弱的字符串匹配
func isDuplicateKeyErr(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505" // unique_violation
	}
	// 兼容非 PostgreSQL 驱动的回退判断
	msg := err.Error()
	return strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "Duplicate entry") ||
		strings.Contains(msg, "unique constraint")
}

// ========== 随机昵称词库 ==========

// 随机昵称词库：形容词 + 名词组合，共 24×24=576 种基础搭配
var nicknameAdjectives = []string{
	"快乐的", "勇敢的", "温柔的", "神秘的", "闪耀的", "自由的",
	"安静的", "活泼的", "优雅的", "酷酷的", "可爱的", "洒脱的",
	"率真的", "淡然的", "灵动的", "坚定的", "开朗的", "恬静的",
	"浪漫的", "慵懒的", "飒爽的", "俏皮的", "沉稳的", "明媚的",
}

var nicknameNouns = []string{
	"小猫", "星辰", "旅人", "风铃", "月光", "海浪",
	"飞鸟", "萤火", "云朵", "清泉", "晚风", "晨曦",
	"星河", "蝴蝶", "鲸鱼", "松鼠", "白鹭", "海鸥",
	"山茶", "银杏", "青柠", "薄荷", "麦穗", "蒲公英",
}

// cryptoRandIntn 使用 crypto/rand 生成 [0, n) 范围内的随机数
// 替代 math/rand，避免伪随机数被预测导致用户名/昵称碰撞或枚举
var cryptoRandIntn = func(n int) int {
	if n <= 0 {
		return 0
	}
	var buf [4]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// 极端情况回退到时间戳，不应发生
		return int(time.Now().UnixNano() % int64(n))
	}
	v := binary.BigEndian.Uint32(buf[:])
	return int(v % uint32(n))
}

// randomNickname 生成随机昵称，冲突时追加随机数字保证唯一
func randomNickname(tx *gorm.DB) string {
	adj := nicknameAdjectives[cryptoRandIntn(len(nicknameAdjectives))]
	noun := nicknameNouns[cryptoRandIntn(len(nicknameNouns))]
	base := adj + noun

	var count int64
	tx.Model(&models.User{}).Where("nickname = ?", base).Count(&count)
	if count == 0 {
		return base
	}
	return base + strconv.Itoa(cryptoRandIntn(9000)+1000)
}

// ========== 共用注册逻辑 ==========

// registerUser 是 AdminService.Create 和 UserService.Register 的共用核心逻辑：
// 邮箱归一化 → 用户名自动生成（email前缀+冲突追加数字）→ 密码哈希 → 事务创建 → 默认昵称
// setExtra=true 时写入 gender/status（管理员创建场景），=false 时走 GORM 默认值（用户自注册场景）
func registerUser(email, password, nickname, phone string, gender, status int8, setExtra bool) (*models.User, error) {
	// 密码复杂度校验
	if err := ValidatePasswordComplexity(password); err != nil {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 空手机号存 NULL 而非空字符串，避免唯一索引冲突
	var phonePtr *string
	if phone != "" {
		phonePtr = &phone
	}

	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	emailPtr := &normalizedEmail
	baseUsername := strings.Split(normalizedEmail, "@")[0]

	user := models.User{
		Email:    emailPtr,
		Password: string(hashed),
		Nickname: nickname,
		Phone:    phonePtr,
	}
	if setExtra {
		user.Gender = gender
		if status == 0 {
			status = 1
		}
		user.Status = status
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		// 重试直到 username 不冲突（最多 10 次）
		username := baseUsername
		usernameConflict := false
		for i := 1; i <= 10; i++ {
			var existing int64
			tx.Model(&models.User{}).Where("username = ?", username).Count(&existing)
			if existing == 0 {
				usernameConflict = false
				break
			}
			usernameConflict = true
			username = baseUsername + strconv.Itoa(i)
		}
		if usernameConflict {
			// 10 次仍冲突，用随机后缀兜底
			username = baseUsername + strconv.Itoa(cryptoRandIntn(10000))
		}
		user.Username = username

		if err := tx.Create(&user).Error; err != nil {
			if isDuplicateKeyErr(err) {
				return NewBusinessError("邮箱已被注册")
			}
			return err
		}
		// Create 后 user.ID 已被回填，此时设置随机默认昵称（不暴露邮箱/ID）
		if user.Nickname == "" {
			user.Nickname = randomNickname(tx)
			if err := tx.Model(&user).Update("nickname", user.Nickname).Error; err != nil {
				return err
			}
		}
		return nil
	})

	return &user, err
}

// ========== 哈希密码工具 ==========

func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed), err
}
