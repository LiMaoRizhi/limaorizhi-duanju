package middleware

import (
	"strings"

	"duanjuhouduan/database"
	"duanjuhouduan/models"
	"duanjuhouduan/utils"

	"github.com/gin-gonic/gin"
)

// CurrentUser 存储在 gin.Context 中的用户信息
type CurrentUser struct {
	UserID   int64
	Username string
	Role     string
}

const ContextUserKey = "current_user"

// parseBearer 从 Authorization 头解析 Bearer token 并返回 claims
func parseBearer(c *gin.Context) (*utils.Claims, bool) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		utils.Unauthorized(c, "missing authorization header")
		c.Abort()
		return nil, false
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		utils.Unauthorized(c, "invalid authorization format")
		c.Abort()
		return nil, false
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		utils.Unauthorized(c, "invalid authorization format")
		c.Abort()
		return nil, false
	}

	claims, err := utils.ParseToken(token)
	if err != nil {
		utils.Unauthorized(c, "invalid or expired token")
		c.Abort()
		return nil, false
	}

	return claims, true
}

// setUserContext 将用户信息存入 gin.Context
func setUserContext(c *gin.Context, claims *utils.Claims) {
	c.Set(ContextUserKey, CurrentUser{
		UserID:   claims.UserID,
		Username: claims.Username,
		Role:     claims.Role,
	})
}

// JWTAuth JWT 认证中间件
// 安全措施：每次请求实时查询用户状态，被封禁用户（status=0）即使持有有效 JWT 也立即失效
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := parseBearer(c)
		if !ok {
			return
		}

		// 实时校验用户是否存在且未被禁用
		var user models.User
		if err := database.DB.Select("status").Where("id = ?", claims.UserID).First(&user).Error; err != nil {
			utils.Unauthorized(c, "用户不存在或已被删除")
			c.Abort()
			return
		}
		if user.Status == 0 {
			utils.Unauthorized(c, "账号已被禁用")
			c.Abort()
			return
		}

		setUserContext(c, claims)
		c.Next()
	}
}

// AdminAuth 管理员认证中间件
// 安全措施：每次请求实时校验管理员账号是否存在且密码版本未变更，
// 改密码后旧 token 立即失效
// 认证顺序：1. Authorization Header (移动端/CLI) 2. httpOnly Cookie (admin-web)
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := parseAdminToken(c)
		if !ok {
			return
		}
		if claims.Role != "admin" {
			utils.Unauthorized(c, "admin access required")
			c.Abort()
			return
		}

		// 实时校验管理员账号是否存在且密码版本匹配
		var admin models.Admin
		if err := database.DB.Select("id", "password_version").Where("id = ?", claims.UserID).First(&admin).Error; err != nil {
			utils.Unauthorized(c, "管理员账号不存在")
			c.Abort()
			return
		}
		// 校验密码版本：改密码后旧 token 失效
		if claims.PasswordVersion != admin.PasswordVersion {
			utils.Unauthorized(c, "登录已过期，请重新登录")
			c.Abort()
			return
		}

		setUserContext(c, claims)
		c.Next()
	}
}

// parseAdminToken 优先从 Authorization Header 读取，回退到 httpOnly Cookie
func parseAdminToken(c *gin.Context) (*utils.Claims, bool) {
	// 1. 尝试 Authorization Header（移动端 / CLI 工具）
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		return parseBearer(c)
	}
	// 2. 回退到 httpOnly Cookie（admin-web 前端）
	cookieToken, err := c.Cookie("admin_token")
	if err == nil && cookieToken != "" {
		claims, err := utils.ParseToken(cookieToken)
		if err != nil {
			utils.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return nil, false
		}
		return claims, true
	}
	utils.Unauthorized(c, "missing authorization")
	c.Abort()
	return nil, false
}

// OptionalAuth 可选认证（不登录也能访问，但登录后有用户信息）
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		token := strings.TrimSpace(parts[1])
		if token == "" {
			c.Next()
			return
		}

		claims, err := utils.ParseToken(token)
		if err == nil {
			// 校验用户是否存在且未被禁用；被封禁用户静默降级为匿名访问（不中断公开接口）
			var user models.User
			if dbErr := database.DB.Select("status").Where("id = ?", claims.UserID).First(&user).Error; dbErr == nil && user.Status == 1 {
				c.Set(ContextUserKey, CurrentUser{
					UserID:   claims.UserID,
					Username: claims.Username,
					Role:     claims.Role,
				})
			}
		}
		c.Next()
	}
}

// GetUser 从 context 获取当前用户
func GetUser(c *gin.Context) *CurrentUser {
	val, exists := c.Get(ContextUserKey)
	if !exists {
		return nil
	}
	user, ok := val.(CurrentUser)
	if !ok {
		return nil
	}
	return &user
}
