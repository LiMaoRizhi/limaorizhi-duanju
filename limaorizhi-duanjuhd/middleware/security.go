package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders 添加安全 HTTP 响应头
// 防御点击劫持、MIME 嗅探、XSS、协议降级等攻击
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 防止页面被 iframe 嵌套（点击劫持防护）
		c.Header("X-Frame-Options", "DENY")
		// 禁止浏览器 MIME 嗅探
		c.Header("X-Content-Type-Options", "nosniff")
		// 启用浏览器内置 XSS 过滤器
		c.Header("X-XSS-Protection", "1; mode=block")
		// HSTS：强制 HTTPS（仅在 HTTPS 请求时生效，开发环境 HTTP 不受影响）
		if c.Request.TLS != nil {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		// CSP：限制资源加载来源
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self'; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'")
		// 控制 Referer 信息泄露
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// BodySizeLimit 全局请求体大小限制中间件
// 防止超大请求体导致内存耗尽（DoS 攻击防护）
// 普通接口限制 2MB，上传接口限制 100MB
const (
	defaultMaxBodyBytes int64 = 2 * 1024 * 1024  // 2MB
	uploadMaxBodyBytes  int64 = 100 * 1024 * 1024 // 100MB
)

func BodySizeLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		maxBytes := defaultMaxBodyBytes
		// 上传接口允许更大的请求体
		path := c.Request.URL.Path
		if path == "/admin/upload/cover" || path == "/admin/upload/video" || path == "/api/user/avatar" {
			maxBytes = uploadMaxBodyBytes
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
