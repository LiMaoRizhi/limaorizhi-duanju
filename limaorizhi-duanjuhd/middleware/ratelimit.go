package middleware

import (
	"context"
	"fmt"
	"sync"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/utils"

	"github.com/gin-gonic/gin"
)

// ========== Redis 分布式限流器（含内存回退） ==========

// visitor 内存回退用的单 key 计数
type visitor struct {
	count    int
	lastTime time.Time
}

type rateLimiter struct {
	name     string // Redis key 前缀
	limit    int
	window   time.Duration
	// 内存回退
	mu       sync.Mutex
	visitors map[string]*visitor
	done     chan struct{}
}

var (
	loginLimiter    *rateLimiter
	playLimiter     *rateLimiter
	registerLimiter *rateLimiter
	sendCodeLimiter *rateLimiter
	allLimiters     []*rateLimiter
)

// InitLimiters 在 config.Load() 和 database.Init() 后调用
func InitLimiters() {
	loginLimiter = newRateLimiter("login", config.AppConf.RateLogin, time.Minute)
	playLimiter = newRateLimiter("play", config.AppConf.RatePlay, time.Minute)
	registerLimiter = newRateLimiter("register", config.AppConf.RateRegister, time.Minute)
	sendCodeLimiter = newRateLimiter("sendcode", config.AppConf.RateSendCode, time.Minute)
	allLimiters = []*rateLimiter{loginLimiter, playLimiter, registerLimiter, sendCodeLimiter}
}

// StopLimiters 停止所有限流器的后台清理 goroutine
func StopLimiters() {
	for _, rl := range allLimiters {
		rl.stop()
	}
}

func newRateLimiter(name string, limit int, window time.Duration) *rateLimiter {
	rl := &rateLimiter{
		name:     name,
		limit:    limit,
		window:   window,
		visitors: make(map[string]*visitor),
		done:     make(chan struct{}),
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				rl.cleanupMemory()
			case <-rl.done:
				return
			}
		}
	}()
	return rl
}

func (rl *rateLimiter) stop() {
	close(rl.done)
}

// allow 检查 key（IP）是否在限流窗口内允许请求
// 优先使用 Redis 分布式限流，Redis 不可用时回退到内存限流
func (rl *rateLimiter) allow(key string) bool {
	if database.RDB != nil {
		ok, err := rl.allowRedis(key)
		if err == nil {
			return ok
		}
		// Redis 出错，回退到内存限流
	}
	return rl.allowMemory(key)
}

// allowRedis 使用 Redis INCR + EXPIRE 实现分布式滑动窗口限流
func (rl *rateLimiter) allowRedis(key string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	redisKey := fmt.Sprintf("ratelimit:%s:%s", rl.name, key)

	count, err := database.RDB.Incr(ctx, redisKey).Result()
	if err != nil {
		return false, err
	}

	// 第一次请求时设置过期时间
	if count == 1 {
		database.RDB.Expire(ctx, redisKey, rl.window)
	}

	return count <= int64(rl.limit), nil
}

// allowMemory 内存回退限流（单机模式）
func (rl *rateLimiter) allowMemory(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	v, exists := rl.visitors[key]
	if !exists || now.Sub(v.lastTime) > rl.window {
		rl.visitors[key] = &visitor{count: 1, lastTime: now}
		return true
	}
	v.count++
	v.lastTime = now
	return v.count <= rl.limit
}

func (rl *rateLimiter) cleanupMemory() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	for k, v := range rl.visitors {
		if now.Sub(v.lastTime) > rl.window {
			delete(rl.visitors, k)
		}
	}
}

// RateLimitLogin 管理员登录限流：每 IP 每分钟 10 次
func RateLimitLogin() gin.HandlerFunc {
	return rateLimitByIP(loginLimiter)
}

// RateLimitPlay 播放计数限流：每 IP 每分钟 30 次
func RateLimitPlay() gin.HandlerFunc {
	return rateLimitByIP(playLimiter)
}

// RateLimitRegister 注册限流：每 IP 每分钟 5 次
func RateLimitRegister() gin.HandlerFunc {
	return rateLimitByIP(registerLimiter)
}

// RateLimitSendCode 发送验证码限流：每 IP 每分钟 3 次
func RateLimitSendCode() gin.HandlerFunc {
	return rateLimitByIP(sendCodeLimiter)
}

func rateLimitByIP(rl *rateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !rl.allow(ip) {
			utils.TooManyRequests(c, "请求过于频繁,请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
