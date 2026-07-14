package middleware

import (
	"log"
	"strings"

	"duanjuhouduan/config"

	"github.com/gin-gonic/gin"
)

// CORS 跨域中间件
// - debug 模式：未配置时默认允许所有来源（开发友好）
// - release 模式：必须通过 ALLOWED_ORIGINS 配置具体域名，否则拒绝启动
func CORS() gin.HandlerFunc {
	allowedOrigin := config.AppConf.AllowedOrigins
	ginMode := config.AppConf.GinMode

	if allowedOrigin == "" {
		if ginMode == "release" {
			log.Fatalf("FATAL: ALLOWED_ORIGINS not set in production. Configure specific origins to prevent CSRF.")
		}
		allowedOrigin = "*"
		log.Println("WARNING: ALLOWED_ORIGINS not set, defaulting to '*' (development only)")
	}

	// 预解析白名单（逗号分隔，去空格）
	var originList []string
	if allowedOrigin != "*" {
		for _, o := range strings.Split(allowedOrigin, ",") {
			o = strings.TrimSpace(o)
			if o != "" {
				originList = append(originList, o)
			}
		}
	}

	return func(c *gin.Context) {
		// 局部变量，避免污染下一次请求
		respOrigin := allowedOrigin

		// 动态回显请求 Origin（仅在白名单内），更安全且支持 credentials
		reqOrigin := c.GetHeader("Origin")
		if reqOrigin != "" && respOrigin != "*" {
			for _, o := range originList {
				if o == reqOrigin {
					respOrigin = reqOrigin
					break
				}
			}
		}

		c.Writer.Header().Set("Access-Control-Allow-Origin", respOrigin)
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")

		// 仅在具体域名时允许 credentials（* 时浏览器会拒绝带凭证的请求）
		if respOrigin != "*" {
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
