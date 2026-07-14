package routes

import (
	"duanjuhouduan/controllers"
	"duanjuhouduan/middleware"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	r := gin.New()

	// 安全：禁用可信代理，使 c.ClientIP() 使用真实 TCP RemoteAddr 而非 X-Forwarded-For
	// 防止攻击者伪造 IP 绕过限流器。若部署在 Nginx 等反代后，需在此配置实际代理 IP：
	//   r.SetTrustedProxies([]string{"10.0.0.2"})
	_ = r.SetTrustedProxies(nil)

	// 全局中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS())
	r.Use(middleware.BodySizeLimit())

	// 静态文件服务（仅公开 covers/videos 子目录，加安全头与禁目录列举）
	staticGrp := r.Group("/static", middleware.StaticSecurity())
	staticGrp.Static("/covers", "./uploads/covers")
	staticGrp.Static("/videos", "./uploads/videos")
	staticGrp.Static("/avatars", "./uploads/avatars")

	// ========== 公开接口（无需认证） ==========
	api := r.Group("/api")
	{
		// 短剧
		api.GET("/dramas", middleware.OptionalAuth(), controllers.AppDramaList)
		api.GET("/dramas/recommend", middleware.OptionalAuth(), controllers.AppDramaRecommend)
		api.GET("/dramas/following", middleware.OptionalAuth(), controllers.AppDramaFollowing)
		api.GET("/dramas/paid", middleware.OptionalAuth(), controllers.AppPaidDramaList)
		api.GET("/dramas/:id", middleware.OptionalAuth(), controllers.AppDramaDetail)
		api.GET("/dramas/:id/episodes", middleware.OptionalAuth(), controllers.AppDramaEpisodes)
		api.POST("/dramas/:id/play", middleware.OptionalAuth(), middleware.RateLimitPlay(), controllers.AppRecordPlay)

		// 分类
		api.GET("/categories", controllers.AppCategoryList)

		// VIP套餐（公开）
		api.GET("/vip/plans", controllers.AppVIPPlanList)

		// 支付宝异步通知（公开，支付宝服务器调用）
		// 仅暴露 POST：GET 会导致支付参数泄露到访问日志且有 CSRF 风险
		api.POST("/payment/notify", controllers.AlipayNotify)

		// 微信支付异步通知（公开，微信支付服务器调用）
		api.POST("/payment/wechat-notify", controllers.WxPayNotify)

		// 用户认证（邮箱登录为主入口）
		api.POST("/auth/login", middleware.RateLimitLogin(), controllers.AppEmailLogin)
		api.POST("/auth/register", middleware.RateLimitRegister(), controllers.AppUserRegister)
		api.POST("/auth/send-code", middleware.RateLimitSendCode(), controllers.AppSendCode)
		api.POST("/auth/reset-password", middleware.RateLimitRegister(), controllers.AppResetPassword)
		// 微信小程序登录（手机号一键登录）
		api.POST("/auth/wx-login", middleware.RateLimitLogin(), controllers.AppWxLogin)

		// 兼容旧路径（用户名登录）
		api.POST("/user/login", middleware.RateLimitLogin(), controllers.AppUserLogin)
		api.POST("/user/register", middleware.RateLimitRegister(), controllers.AppUserRegister)
	}

	// ========== 用户需认证接口 ==========
	apiAuth := r.Group("/api")
	apiAuth.Use(middleware.JWTAuth())
	{
		apiAuth.GET("/user/info", controllers.AppUserInfo)
		apiAuth.PUT("/user/profile", controllers.AppUpdateProfile)
		apiAuth.POST("/user/avatar", controllers.AppUploadAvatar)

		// 点赞/收藏/历史/关注
		apiAuth.POST("/user/like", controllers.AppToggleLike)
		apiAuth.POST("/user/collect", controllers.AppToggleCollect)
		apiAuth.GET("/user/collects", controllers.AppCollectList)
		apiAuth.GET("/user/likes", controllers.AppLikeList)
		apiAuth.POST("/user/history", controllers.AppSaveHistory)
		apiAuth.GET("/user/history", controllers.AppHistoryList)
		apiAuth.GET("/user/history/:dramaId", controllers.AppHistoryByDrama)
		apiAuth.POST("/user/follow", controllers.AppFollowUser)

		// 申诉
		apiAuth.POST("/user/appeal", controllers.AppSubmitAppeal)

		// 支付订单
		apiAuth.POST("/payment/order", controllers.AppCreateOrder)
		apiAuth.GET("/payment/order/:order_no", controllers.AppQueryOrderStatus)

		// 解锁状态查询
		apiAuth.GET("/user/unlock", controllers.AppCheckUnlock)

		// 钻石兑换
		apiAuth.GET("/user/diamond/balance", controllers.AppDiamondBalance)
		apiAuth.GET("/user/diamond/history", controllers.AppDiamondHistory)
		apiAuth.POST("/diamond/exchange-vip", controllers.AppExchangeVip)
		apiAuth.POST("/diamond/exchange-drama", controllers.AppExchangeDrama)

		// 打卡签到
		apiAuth.GET("/user/check-in/status", controllers.AppCheckInStatus)
		apiAuth.POST("/user/check-in", controllers.AppCheckIn)
	}

	// ========== 管理后台接口 ==========
	adminAuth := r.Group("/admin")
	adminAuth.Use(middleware.AdminAuth())
	{
		// 管理员个人信息（前端刷新后恢复会话用）
		adminAuth.GET("/me", controllers.AdminMe)

		// 短剧管理
		adminAuth.GET("/dramas", controllers.AdminDramaList)
		adminAuth.GET("/dramas/:id", controllers.AdminDramaGet)
		adminAuth.POST("/dramas", controllers.AdminDramaCreate)
		adminAuth.POST("/dramas/publish", controllers.AdminDramaPublish)
		adminAuth.PUT("/dramas/:id", controllers.AdminDramaUpdate)
		adminAuth.DELETE("/dramas/:id", controllers.AdminDramaDelete)
		adminAuth.PUT("/dramas/:id/status", controllers.AdminDramaUpdateStatus)

		// 文件上传
		adminAuth.POST("/upload/cover", controllers.AdminUploadCover)
		adminAuth.POST("/upload/video", controllers.AdminUploadVideo)

		// 媒体库管理
		adminAuth.GET("/media", controllers.AdminMediaList)
		adminAuth.DELETE("/media/:id", controllers.AdminMediaDelete)

		// 集数管理
		adminAuth.GET("/episodes/:dramaId", controllers.AdminEpisodeList)
		adminAuth.POST("/episodes", controllers.AdminEpisodeCreate)
		adminAuth.PUT("/episodes/:id", controllers.AdminEpisodeUpdate)
		adminAuth.DELETE("/episodes/:id", controllers.AdminEpisodeDelete)

		// 分类管理
		adminAuth.GET("/categories", controllers.AdminCategoryList)
		adminAuth.POST("/categories", controllers.AdminCategoryCreate)
		adminAuth.PUT("/categories/:id", controllers.AdminCategoryUpdate)
		adminAuth.DELETE("/categories/:id", controllers.AdminCategoryDelete)

		// 用户管理
		adminAuth.GET("/users", controllers.AdminUserList)
		adminAuth.GET("/users/:id/detail", controllers.AdminUserDetail)
		adminAuth.POST("/users", controllers.AdminUserCreate)
		adminAuth.PUT("/users/:id", controllers.AdminUserUpdate)
		adminAuth.DELETE("/users/:id", controllers.AdminUserDelete)

		// 统计数据
		adminAuth.GET("/stats", controllers.AdminStats)

		// 申诉管理
		adminAuth.GET("/appeals", controllers.AdminAppealList)
		adminAuth.PUT("/appeals/:id", controllers.AdminAppealUpdate)

		// VIP 套餐管理
		adminAuth.GET("/vip/plans", controllers.AdminVIPPlanList)
		adminAuth.POST("/vip/plans", controllers.AdminVIPPlanCreate)
		adminAuth.PUT("/vip/plans/:id", controllers.AdminVIPPlanUpdate)
		adminAuth.DELETE("/vip/plans/:id", controllers.AdminVIPPlanDelete)

		// 订单管理
		adminAuth.GET("/orders", controllers.AdminOrderList)

		// 系统配置管理
		adminAuth.GET("/config", controllers.AdminConfigList)
		adminAuth.PUT("/config", controllers.AdminConfigUpdate)

		// 钻石管理
		adminAuth.GET("/diamonds/transactions", controllers.AdminDiamondTransactions)
		adminAuth.POST("/users/:id/diamonds", controllers.AdminDiamondAdjust)
	}

	// 管理员登录（无需认证，加限流防暴破）
	r.POST("/admin/login", middleware.RateLimitLogin(), controllers.AdminLogin)
	// 管理员登出（清除 Cookie，无需认证）
	r.POST("/admin/logout", controllers.AdminLogout)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "duanju backend is running"})
	})

	return r
}
