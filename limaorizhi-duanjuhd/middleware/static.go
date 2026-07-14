package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// StaticSecurity 静态文件服务安全中间件：
// 1. 添加 X-Content-Type-Options: nosniff 防止浏览器嗅探 MIME
// 2. 禁止目录列举（路径以 / 结尾时返回 404）
// 3. 阻止访问隐藏文件（以 . 开头的文件名）
func StaticSecurity() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 防止目录列举：以 / 结尾或路径中含 /./ /../
		path := c.Request.URL.Path
		if strings.HasSuffix(path, "/") && path != "/static/" {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		// 阻止路径穿越和隐藏文件访问
		if strings.Contains(path, "/.") || strings.Contains(path, "..") {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Cache-Control", "public, max-age=3600")
		c.Next()
	}
}
