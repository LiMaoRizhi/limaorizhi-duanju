package config

import (
	crypto_rand "crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	DBTimezone string

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	JWTSecret string
	JWTExpire int

	ServerPort   string
	GinMode      string
	AllowedOrigins string

	UploadDir     string
	MaxUploadSize int64 // bytes
	MaxVideoSize  int64 // bytes

	// FFmpeg 路径，为空则自动查找（PATH > tools/ffmpeg.exe）
	FFmpegPath string

	// SMTP 邮件发送
	SMTPHost string
	SMTPPort string
	SMTPUser string // 发件邮箱账号
	SMTPPass string // 发件邮箱密码/授权码
	SMTPFrom string // 发件人显示名称

	// 限流配置（每分钟允许次数，0=使用默认值）
	RateLogin    int
	RatePlay     int
	RateRegister int
	RateSendCode int

	// 支付宝配置
	AlipayAppID      string
	AlipayPrivateKey string // 应用私钥(RSA2)
	AlipayPublicKey  string // 支付宝公钥
	AlipayNotifyURL  string // 异步通知URL
	AlipayIsProd     bool   // 是否生产环境

	// 微信小程序配置（登录用）
	WechatAppID     string
	WechatAppSecret string

	// 微信支付配置（V3 API）
	WechatMchID            string // 商户号
	WechatMchSerialNo      string // 商户证书序列号
	WechatMchAPIV3Key      string // APIv3密钥（用于回调解密）
	WechatMchPrivateKey    string // 商户私钥（PEM格式内容或文件路径）
	WechatPayNotifyURL     string // 微信支付回调通知URL
	WechatPayPlatformCert  string // 微信支付平台证书（PEM格式内容或文件路径，用于回调验签）

	// 服务器基础URL（用于拼接完整静态资源地址）
	ServerBaseURL  string
	// 支付宝同步返回URL（用户支付完成后浏览器跳转）
	AlipayReturnURL string

	// 钻石奖励配置
	DiamondCheckinReward int  // 每次签到奖励钻石数
	DiamondVipPerDay     int  // 兑换1天VIP所需钻石数
	DiamondDramaUnlock  int  // 兑换解锁一个短剧所需钻石数
}

var AppConf *Config

// insecureDefaultJWTSecret 历史弱默认密钥，仅用于检测用户是否仍在使用已知弱值
const insecureDefaultJWTSecret = "duanju-secret-key-2024"

func Load() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	AppConf = &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "duanju_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		DBTimezone: getEnv("DB_TIMEZONE", "Asia/Shanghai"),

		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),

		JWTSecret: getEnv("JWT_SECRET", ""),
		JWTExpire: getEnvInt("JWT_EXPIRE", 24),

		ServerPort:    getEnv("SERVER_PORT", "8080"),
		GinMode:       getEnv("GIN_MODE", "debug"),
		AllowedOrigins: getEnv("ALLOWED_ORIGINS", ""),

		UploadDir:     getEnv("UPLOAD_DIR", "./uploads"),
		MaxUploadSize: getEnvInt64("MAX_UPLOAD_SIZE", 10*1024*1024),  // 10MB
		MaxVideoSize:  getEnvInt64("MAX_VIDEO_SIZE", 500*1024*1024),  // 500MB
		FFmpegPath:  getEnv("FFMPEG_PATH", ""),

		SMTPHost: getEnv("SMTP_HOST", ""),
		SMTPPort: getEnv("SMTP_PORT", "587"),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),
		SMTPFrom: getEnv("SMTP_FROM", "短剧APP"),

		RateLogin:    getEnvInt("RATE_LOGIN", 10),
		RatePlay:     getEnvInt("RATE_PLAY", 30),
		RateRegister: getEnvInt("RATE_REGISTER", 5),
		RateSendCode: getEnvInt("RATE_SEND_CODE", 3),

		AlipayAppID:      getEnv("ALIPAY_APP_ID", ""),
		AlipayPrivateKey: getEnv("ALIPAY_PRIVATE_KEY", ""),
		AlipayPublicKey:  getEnv("ALIPAY_PUBLIC_KEY", ""),
		AlipayNotifyURL:  getEnv("ALIPAY_NOTIFY_URL", ""),
		AlipayIsProd:     getEnv("ALIPAY_IS_PROD", "false") == "true",

		WechatAppID:     getEnv("WECHAT_APP_ID", ""),
		WechatAppSecret: getEnv("WECHAT_APP_SECRET", ""),

		WechatMchID:            getEnv("WECHAT_MCH_ID", ""),
		WechatMchSerialNo:      getEnv("WECHAT_MCH_SERIAL_NO", ""),
		WechatMchAPIV3Key:      getEnv("WECHAT_MCH_API_V3_KEY", ""),
		WechatMchPrivateKey:    getEnv("WECHAT_MCH_PRIVATE_KEY", ""),
		WechatPayNotifyURL:     getEnv("WECHAT_PAY_NOTIFY_URL", ""),
		WechatPayPlatformCert:  getEnv("WECHAT_PAY_PLATFORM_CERT", ""),

		ServerBaseURL:   getEnv("SERVER_BASE_URL", ""),
		AlipayReturnURL: getEnv("ALIPAY_RETURN_URL", ""),

		DiamondCheckinReward: getEnvInt("DIAMOND_CHECKIN_REWARD", 10),
		DiamondVipPerDay:     getEnvInt("DIAMOND_VIP_PER_DAY", 100),
		DiamondDramaUnlock:  getEnvInt("DIAMOND_DRAMA_UNLOCK", 50),
	}

	// JWT 密钥校验：debug 和 release 模式都要求配置独立密钥
	// 不再回退到硬编码弱默认值，从根源杜绝密钥泄露风险
	if AppConf.JWTSecret == "" || AppConf.JWTSecret == insecureDefaultJWTSecret {
		if AppConf.GinMode == "release" {
			log.Fatalf("FATAL: JWT_SECRET not set or insecure in production mode. Set a strong random secret (>=32 bytes) in .env")
		}
		// debug 模式也拒绝使用弱默认值，生成临时随机密钥供开发使用
		log.Println("WARNING: JWT_SECRET not set or insecure, generating a temporary random secret for dev mode.")
		log.Println("WARNING: Set JWT_SECRET in .env for stable sessions across restarts.")
		tmpSecret := make([]byte, 32)
		if _, err := crypto_rand.Read(tmpSecret); err != nil {
			log.Fatalf("FATAL: Failed to generate random JWT secret: %v", err)
		}
		AppConf.JWTSecret = hex.EncodeToString(tmpSecret)
	} else if len(AppConf.JWTSecret) < 32 {
		log.Printf("WARNING: JWT_SECRET is short (%d bytes), recommend >=32 bytes for security", len(AppConf.JWTSecret))
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return i
}

func getEnvInt64(key string, fallback int64) int64 {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	i, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return fallback
	}
	return i
}
