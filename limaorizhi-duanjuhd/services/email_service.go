package services

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
)

// 验证码相关常量
const (
	codeTTL        = 5 * time.Minute   // 验证码有效期
	cooldownTTL    = 60 * time.Second  // 发送冷却时间
	maxRetryTimes  = 5                 // 验证码最大尝试次数
	codeKeyPrefix  = "verify:code:"
	cooldownKey    = "verify:cooldown:"
	retryKeyPrefix = "verify:retry:"
	redisTimeout   = 5 * time.Second    // Redis 操作超时时间
)

// redisContext 创建带超时的 context，防止 Redis 操作无限挂起
func redisContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), redisTimeout)
}

// memCodeEntry 内存中的验证码条目（Redis 不可用时的兜底）
type memCodeEntry struct {
	code       string
	retryCount int
	expiresAt  time.Time
	cooldownAt time.Time // 发送冷却到期时间，Redis 不可用时使用
}

// memCodeStore 内存验证码存储，带锁保护
var (
	memCodeStore     = make(map[string]*memCodeEntry)
	memCodeStoreMu   sync.Mutex
	memCleanupStarted sync.Once
)

// startMemCodeCleanup 启动后台清理 goroutine，定期清除过期的内存验证码
// 防止 Redis 长时间不可用时 memCodeStore 无限增长导致内存泄漏
func startMemCodeCleanup() {
	memCleanupStarted.Do(func() {
		go func() {
			ticker := time.NewTicker(2 * time.Minute)
			defer ticker.Stop()
			for range ticker.C {
				memCodeStoreMu.Lock()
				now := time.Now()
				for email, entry := range memCodeStore {
					// 清除已过期的条目（验证码过期且冷却期已过）
					if now.After(entry.expiresAt) && now.After(entry.cooldownAt) {
						delete(memCodeStore, email)
					}
				}
				memCodeStoreMu.Unlock()
			}
		}()
	})
}

// EmailService 邮箱服务
type EmailService struct{}

var emailService = &EmailService{}

// GetEmailService 获取邮箱服务实例
func GetEmailService() *EmailService {
	// 懒启动内存验证码清理 goroutine
	startMemCodeCleanup()
	return emailService
}

// GenerateCode 生成6位随机数字验证码
func (s *EmailService) GenerateCode() string {
	maxNum := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, maxNum)
	if err != nil {
		// 回退到时间戳生成，极端情况不应发生
		return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

// SendAndStoreCode 生成验证码、存入存储并发送邮件
// type: "register" 或 "reset"
func (s *EmailService) SendAndStoreCode(email, purpose string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	rdb := database.RDB
	ctx, cancel := redisContext()
	defer cancel()

	code := s.GenerateCode()

	// 尝试 Redis 存储验证码 + 冷却检查
	redisOK := true
	cooldown := fmt.Sprintf("%s%s", cooldownKey, email)
	cooldownSet, err := rdb.SetNX(ctx, cooldown, 1, cooldownTTL).Result()
	if err != nil {
		log.Printf("WARNING: Redis unavailable, falling back to memory: %v", err)
		redisOK = false
	} else if !cooldownSet {
		return fmt.Errorf("发送过于频繁，请%d秒后再试", int(cooldownTTL.Seconds()))
	}

	if redisOK {
		codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, email)
		retryKey := fmt.Sprintf("%s%s", retryKeyPrefix, email)
		if err := rdb.Set(ctx, codeKey, code, codeTTL).Err(); err != nil {
			log.Printf("WARNING: Redis Set failed, falling back to memory: %v", err)
			redisOK = false
		} else {
			if err := rdb.Set(ctx, retryKey, "0", codeTTL).Err(); err != nil {
				log.Printf("WARNING: Redis Set retryKey failed: %v", err)
			}
		}
	}

	// Redis 不可用 → 内存兜底（含冷却检查）
	if !redisOK {
		memCodeStoreMu.Lock()
		now := time.Now()
		if existing, exists := memCodeStore[email]; exists && now.Before(existing.cooldownAt) {
			memCodeStoreMu.Unlock()
			return fmt.Errorf("发送过于频繁，请%d秒后再试", int(cooldownTTL.Seconds()))
		}
		memCodeStore[email] = &memCodeEntry{
			code:       code,
			expiresAt:  now.Add(codeTTL),
			cooldownAt: now.Add(cooldownTTL),
		}
		memCodeStoreMu.Unlock()
		log.Printf("INFO: Verification code stored in memory for %s", email)
	}

	// 发送邮件（SMTP 未配置时打印到控制台）
	return s.sendEmail(email, code, purpose)
}

// VerifyCode 校验验证码，通过后删除
func (s *EmailService) VerifyCode(email, code string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	// 先尝试 Redis
	if stored, retryCount, ok := s.verifyFromRedis(email, code); ok {
		return true, nil
	} else if stored != "" {
		// Redis 中有验证码但不匹配
		if retryCount >= maxRetryTimes {
			return false, fmt.Errorf("验证码错误次数过多，请重新获取")
		}
		return false, fmt.Errorf("验证码错误")
	}

	// Redis 不可用 → 内存兜底
	memCodeStoreMu.Lock()
	defer memCodeStoreMu.Unlock()

	entry, exists := memCodeStore[email]
	if !exists || time.Now().After(entry.expiresAt) {
		if exists {
			delete(memCodeStore, email)
		}
		return false, fmt.Errorf("验证码已过期或不存在，请重新获取")
	}

	if entry.retryCount >= maxRetryTimes {
		delete(memCodeStore, email)
		return false, fmt.Errorf("验证码错误次数过多，请重新获取")
	}

	if entry.code != code {
		entry.retryCount++
		return false, fmt.Errorf("验证码错误")
	}

	// 验证成功
	delete(memCodeStore, email)
	return true, nil
}

// verifyFromRedis 尝试从 Redis 校验验证码
// 返回: storedCode, retryCount, verified
func (s *EmailService) verifyFromRedis(email, code string) (string, int, bool) {
	rdb := database.RDB
	ctx, cancel := redisContext()
	defer cancel()

	codeKey := fmt.Sprintf("%s%s", codeKeyPrefix, email)
	retryKey := fmt.Sprintf("%s%s", retryKeyPrefix, email)

	stored, err := rdb.Get(ctx, codeKey).Result()
	if err != nil {
		// Redis 不可用 → 返回空，调用方走内存
		return "", 0, false
	}

	retryStr, _ := rdb.Get(ctx, retryKey).Result()
	retryCount := 0
	if retryStr != "" {
		fmt.Sscanf(retryStr, "%d", &retryCount)
	}

	if retryCount >= maxRetryTimes {
		rdb.Del(ctx, codeKey, retryKey)
		return stored, retryCount, false
	}

	if stored != code {
		rdb.Incr(ctx, retryKey)
		return stored, retryCount, false
	}

	// 验证成功
	rdb.Del(ctx, codeKey, retryKey)
	return stored, retryCount, true
}

// sendEmail 发送邮件：debug 模式打印到控制台，配置了 SMTP 则实际发送
func (s *EmailService) sendEmail(to, code, purpose string) error {
	c := config.AppConf
	subject := "验证码"
	body := fmt.Sprintf("您的验证码是：%s，有效期%d分钟。如非本人操作请忽略此邮件。", code, int(codeTTL.Minutes()))

	if purpose == "reset" {
		subject = "密码重置验证码"
		body = fmt.Sprintf("您正在重置密码，验证码是：%s，有效期%d分钟。如非本人操作请立即修改密码。", code, int(codeTTL.Minutes()))
	}

	// 仅 debug 模式打印验证码到控制台；release 模式禁止输出验证码到日志
	if c.GinMode != "release" {
		log.Printf("========== 验证码 ==========\n收件人: %s\n主题: %s\n验证码: %s\n有效期: %d分钟\n====================================", to, subject, code, int(codeTTL.Minutes()))
	}

	// 未配置 SMTP → 仅控制台输出（debug）或静默返回（release）
	if c.SMTPHost == "" || c.SMTPUser == "" {
		if c.GinMode == "release" {
			log.Printf("WARNING: SMTP not configured, verification code for %s was not sent", to)
			return fmt.Errorf("邮件服务未配置，无法发送验证码")
		}
		return nil
	}

	// 配置了 SMTP → 实际发送
	from := c.SMTPUser
	fromName := c.SMTPFrom
	if fromName == "" {
		fromName = "短剧APP"
	}

	msg := fmt.Sprintf("From: %s <%s>\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n"+
		"\r\n"+
		"%s\r\n",
		fromName, from, to, subject, body)

	addr := fmt.Sprintf("%s:%s", c.SMTPHost, c.SMTPPort)
	auth := smtp.PlainAuth("", c.SMTPUser, c.SMTPPass, c.SMTPHost)

	// 端口 465 使用隐式 TLS（SSL），端口 587/25 使用 STARTTLS
	if c.SMTPPort == "465" {
		if err := sendMailSSL(addr, auth, from, []string{to}, []byte(msg)); err != nil {
			clearCooldown(to)
			log.Printf("ERROR: Failed to send email to %s: %v", to, err)
			return fmt.Errorf("邮件发送失败，请稍后重试")
		}
	} else {
		if err := smtp.SendMail(addr, auth, from, []string{to}, []byte(msg)); err != nil {
			clearCooldown(to)
			log.Printf("ERROR: Failed to send email to %s: %v", to, err)
			return fmt.Errorf("邮件发送失败，请稍后重试")
		}
	}

	log.Printf("Verification code email sent to %s", to)
	return nil
}

// sendMailSSL 通过隐式 TLS（端口 465）发送邮件
// Go 标准库 net/smtp.SendMail 仅支持 STARTTLS，不支持 465 端口的隐式 SSL
func sendMailSSL(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	host := strings.Split(addr, ":")[0]
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return fmt.Errorf("TLS 连接失败: %w", err)
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("创建 SMTP 客户端失败: %w", err)
	}
	defer c.Close()

	if err = c.Auth(auth); err != nil {
		return fmt.Errorf("认证失败: %w", err)
	}
	if err = c.Mail(from); err != nil {
		return fmt.Errorf("设置发件人失败: %w", err)
	}
	for _, rcpt := range to {
		if err = c.Rcpt(rcpt); err != nil {
			return fmt.Errorf("设置收件人失败: %w", err)
		}
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("打开 DATA 失败: %w", err)
	}
	if _, err = w.Write(msg); err != nil {
		return fmt.Errorf("写入邮件内容失败: %w", err)
	}
	if err = w.Close(); err != nil {
		return fmt.Errorf("关闭 DATA 失败: %w", err)
	}

	return c.Quit()
}

// clearCooldown 清除发送冷却，允许用户立即重试（SMTP 发送失败时调用）
func clearCooldown(email string) {
	rdb := database.RDB
	ctx, cancel := redisContext()
	defer cancel()
	cooldown := fmt.Sprintf("%s%s", cooldownKey, email)
	rdb.Del(ctx, cooldown)

	// 同时清除内存模式下的冷却（Redis 不可用时）
	memCodeStoreMu.Lock()
	if entry, exists := memCodeStore[email]; exists {
		entry.cooldownAt = time.Time{} // 置零，允许立即重试
	}
	memCodeStoreMu.Unlock()
}

