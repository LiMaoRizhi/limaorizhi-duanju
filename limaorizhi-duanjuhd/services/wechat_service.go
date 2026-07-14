package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/models"
	"duanjuhouduan/utils"

	"golang.org/x/crypto/bcrypt"
)

// ========== 微信小程序登录 ==========

var (
	wechatAccessToken     string
	wechatTokenExpireAt   time.Time
	wechatTokenMu         sync.Mutex
)

// code2SessionResponse 微信 code2session 接口响应
type code2SessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// phoneNumberResponse 微信获取手机号接口响应
type phoneNumberResponse struct {
	ErrCode  int    `json:"errcode"`
	ErrMsg   string `json:"errmsg"`
	PhoneInfo struct {
		PhoneNumber     string `json:"phoneNumber"`     // 用户绑定的手机号
		PurePhoneNumber string `json:"purePhoneNumber"` // 没有区号的手机号
		CountryCode     string `json:"countrycode"`
	} `json:"phone_info"`
}

// WxCode2Session 用 code 调用微信 code2session 接口获取 openid
func WxCode2Session(code string) (openid string, err error) {
	c := config.AppConf
	if c.WechatAppID == "" || c.WechatAppSecret == "" {
		return "", NewBusinessError("微信小程序配置未设置")
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		c.WechatAppID, c.WechatAppSecret, code)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var result code2SessionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return "", NewBusinessError(fmt.Sprintf("微信登录失败: %s", result.ErrMsg))
	}

	if result.OpenID == "" {
		return "", NewBusinessError("获取微信 openid 失败")
	}

	return result.OpenID, nil
}

// getWxAccessToken 获取微信 access_token（带缓存，2小时有效期，提前5分钟刷新）
func getWxAccessToken() (string, error) {
	wechatTokenMu.Lock()
	defer wechatTokenMu.Unlock()

	// 缓存有效则直接返回
	if wechatAccessToken != "" && time.Now().Before(wechatTokenExpireAt) {
		return wechatAccessToken, nil
	}

	c := config.AppConf
	url := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		c.WechatAppID, c.WechatAppSecret)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return "", NewBusinessError(fmt.Sprintf("获取 access_token 失败: %s", result.ErrMsg))
	}

	wechatAccessToken = result.AccessToken
	// 提前 5 分钟过期，避免边界时间请求失败
	wechatTokenExpireAt = time.Now().Add(time.Duration(result.ExpiresIn-300) * time.Second)

	return wechatAccessToken, nil
}

// WxGetPhoneNumber 用 phoneCode 获取用户手机号
func WxGetPhoneNumber(phoneCode string) (phone string, err error) {
	accessToken, err := getWxAccessToken()
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=%s", accessToken)
	reqBody := fmt.Sprintf(`{"code":"%s"}`, phoneCode)

	resp, err := http.Post(url, "application/json", strings.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("请求微信接口失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var result phoneNumberResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return "", NewBusinessError(fmt.Sprintf("获取手机号失败: %s", result.ErrMsg))
	}

	if result.PhoneInfo.PhoneNumber == "" {
		return "", NewBusinessError("获取手机号为空")
	}

	return result.PhoneInfo.PhoneNumber, nil
}

// WxPhoneLogin 微信手机号登录：用 openid + 手机号查/建用户，返回 user
// 用户不存在时自动注册（username=手机号，phone=手机号，随机密码）
func WxPhoneLogin(phone, openid string) (*models.User, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return nil, NewBusinessError("手机号不能为空")
	}

	var user models.User
	err := database.DB.Where("phone = ?", phone).First(&user).Error
	if err == nil {
		// 用户已存在，更新 openid（首次微信登录时保存）
		if user.Status == 0 {
			return nil, NewBusinessError("账号已被禁用，请联系管理员")
		}
		// openid 变化时更新（用户可能从其他渠道注册，首次微信登录需保存 openid）
		if user.OpenID == nil || *user.OpenID != openid {
			database.DB.Model(&user).Update("openid", openid)
			user.OpenID = &openid
		}
		return &user, nil
	}

	// 用户不存在，自动注册
	// 生成随机密码（用户不需要知道，微信登录不需要密码）
	shortOpenID := openid
	if len(shortOpenID) > 8 {
		shortOpenID = shortOpenID[:8]
	}
	randomPassword := fmt.Sprintf("wx_%d_%s", time.Now().UnixNano(), shortOpenID)
	hashed, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码哈希失败: %w", err)
	}

	phonePtr := &phone
	username := "wx_" + phone // 微信用户用户名前缀

	// 检查用户名冲突
	var existing int64
	database.DB.Model(&models.User{}).Where("username = ?", username).Count(&existing)
	if existing > 0 {
		username = username + "_" + fmt.Sprintf("%d", time.Now().UnixNano()%10000)
	}

	openidPtr := &openid
	user = models.User{
		Username: username,
		Phone:    phonePtr,
		OpenID:   openidPtr,
		Password: string(hashed),
	}

	// 直接创建
	if err := database.DB.Create(&user).Error; err != nil {
		if isDuplicateKeyErr(err) {
			// 手机号已被注册（并发场景），重新查询
			if err := database.DB.Where("phone = ?", phone).First(&user).Error; err != nil {
				return nil, fmt.Errorf("查询用户失败: %w", err)
			}
			// 更新 openid（与正常登录路径一致，确保微信支付能获取到 openid）
			if user.OpenID == nil || *user.OpenID != openid {
				database.DB.Model(&user).Update("openid", openid)
				user.OpenID = &openid
			}
			return &user, nil
		}
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	// 设置随机昵称
	nickname := randomNickname(database.DB)
	if nickname == "" {
		nickname = "用户" + phone[len(phone)-4:]
	}
	database.DB.Model(&user).Update("nickname", nickname)
	user.Nickname = nickname

	log.Printf("WxPhoneLogin: new user registered, phone=%s, openid=%s", phone, openid)

	return &user, nil
}

// WxLoginComplete 完整微信登录流程：code → openid, phoneCode → phone, 登录/注册 → token+user
func WxLoginComplete(code, phoneCode string) (string, *models.User, error) {
	// 1. 获取 openid
	openid, err := WxCode2Session(code)
	if err != nil {
		return "", nil, err
	}

	// 2. 获取手机号
	phone, err := WxGetPhoneNumber(phoneCode)
	if err != nil {
		return "", nil, err
	}

	// 3. 查/建用户
	user, err := WxPhoneLogin(phone, openid)
	if err != nil {
		return "", nil, err
	}

	// 4. 生成 token
	token, err := utils.GenerateToken(user.ID, user.Username, "user")
	if err != nil {
		return "", nil, fmt.Errorf("生成 token 失败: %w", err)
	}

	return token, user, nil
}
