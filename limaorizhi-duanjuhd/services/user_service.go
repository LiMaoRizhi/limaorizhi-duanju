package services

import (
	"errors"
	"log"
	"strings"
	"time"

	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ========== 用户 Service ==========

type UserService struct{}

// Register 邮箱注册：username 自动从 email 前缀生成，避免冲突
func (s *UserService) Register(d dto.UserRegisterDTO) (*models.User, error) {
	return registerUser(d.Email, d.Password, d.Nickname, d.Phone, 0, 0, false)
}

// Login 用户名登录（保留兼容，App 端用 EmailLogin）
func (s *UserService) Login(username, password string) (*models.User, error) {
	var user models.User
	err := database.DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, NewBusinessError("用户名或密码错误")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, NewBusinessError("用户名或密码错误")
	}

	// 检查账号状态：禁用用户不允许登录
	if user.Status == 0 {
		return nil, NewBusinessError("账号已被禁用，请联系管理员")
	}
	return &user, nil
}

// EmailLogin 邮箱登录（App 端主要入口）
func (s *UserService) EmailLogin(email, password string) (*models.User, error) {
	var user models.User
	email = strings.ToLower(strings.TrimSpace(email))
	err := database.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, NewBusinessError("邮箱或密码错误")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, NewBusinessError("邮箱或密码错误")
	}

	// 检查账号状态：禁用用户不允许登录
	if user.Status == 0 {
		return nil, NewBusinessError("账号已被禁用，请联系管理员")
	}
	return &user, nil
}

// ToUserInfoDTO 将 User 转为前端需要的 DTO（字段对齐：avatar_url）
func (s *UserService) ToUserInfoDTO(u *models.User) dto.UserInfoDTO {
	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	isVip := u.VipExpireTime != nil && u.VipExpireTime.After(time.Now())
	return dto.UserInfoDTO{
		ID:            u.ID,
		Email:         email,
		Nickname:      u.Nickname,
		AvatarUrl:     u.Avatar,
		IsVip:         isVip,
		VipExpireTime: u.VipExpireTime,
		Diamonds:      u.Diamonds,
	}
}

func (s *UserService) GetByID(id int64) (*models.User, error) {
	var user models.User
	err := database.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateProfile 更新用户昵称
func (s *UserService) UpdateProfile(userID int64, d dto.UpdateProfileDTO) (*models.User, error) {
	updates := map[string]interface{}{}
	if d.Nickname != nil {
		nickname := strings.TrimSpace(*d.Nickname)
		if nickname == "" {
			return nil, NewBusinessError("昵称不能为空")
		}
		if len([]rune(nickname)) > 20 {
			return nil, NewBusinessError("昵称不能超过20个字符")
		}
		updates["nickname"] = nickname
	}

	if len(updates) == 0 {
		return nil, ErrNoFieldsToUpdate
	}

	result := database.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return s.GetByID(userID)
}

// UpdateAvatar 更新用户头像
func (s *UserService) UpdateAvatar(userID int64, avatarURL string) (*models.User, error) {
	result := database.DB.Model(&models.User{}).Where("id = ?", userID).Update("avatar", avatarURL)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return s.GetByID(userID)
}

// ResetPassword 重置密码（验证码已由 controller 校验）
// 安全考虑：无论邮箱是否注册都返回成功，防止邮箱枚举攻击
// 如果邮箱不存在，验证码校验已在 controller 层失败（验证码不会匹配不存在的邮箱记录），
// 所以到达此方法时邮箱一定有效。但仍做防御性处理。
func (s *UserService) ResetPassword(email, newPassword string) error {
	// 密码复杂度校验
	if err := ValidatePasswordComplexity(newPassword); err != nil {
		return err
	}

	email = strings.ToLower(strings.TrimSpace(email))
	var user models.User
	err := database.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 邮箱不存在：静默返回 nil，不泄露邮箱是否已注册
			// 验证码已在 controller 层校验通过，理论上不会走到这里
			log.Printf("ResetPassword: email %s not found after code verification", email)
			return nil
		}
		return err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return database.DB.Model(&user).Update("password", string(hashed)).Error
}
