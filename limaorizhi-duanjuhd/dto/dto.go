package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// LoginDTO 登录请求（用户名+密码，管理后台用）
type LoginDTO struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// EmailLoginDTO 邮箱登录请求（App 端用）
type EmailLoginDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResult 登录返回（管理后台用，仅 token+基本信息）
type LoginResult struct {
	Token           string `json:"token"`
	Username        string `json:"username"`
	Role            string `json:"role"`
	UserID          int64  `json:"-"`            // 内部使用，不暴露给客户端
	PasswordVersion int    `json:"-"`            // 内部使用，不暴露给客户端
}

// UserInfoDTO 用户信息（App 端登录/查询用户返回）
// avatar_url 字段名与前端 User.avatarUrl 对齐
type UserInfoDTO struct {
	ID            int64      `json:"id"`
	Email         string     `json:"email"`
	Nickname      string     `json:"nickname"`
	AvatarUrl     string     `json:"avatar_url"`
	IsVip         bool       `json:"is_vip"`
	VipExpireTime *time.Time `json:"vip_expire_time,omitempty"`
	Diamonds      int        `json:"diamonds"`
}

// EmailLoginResult 邮箱登录返回（App 端用，含完整 user 对象）
type EmailLoginResult struct {
	Token string      `json:"token"`
	User  UserInfoDTO `json:"user"`
}

// DramaCreateDTO 新增短剧
type DramaCreateDTO struct {
	Title         string          `json:"title" binding:"required,max=100"`
	CoverURL      string          `json:"cover_url" binding:"max=500"`
	Description   string          `json:"description" binding:"max=2000"`
	CategoryID    *int64          `json:"category_id"`
	Tags          string          `json:"tags" binding:"max=255"`
	TotalEpisodes int             `json:"total_episodes"`
	Status        int8            `json:"status"`
	IsFree        int8            `json:"is_free"`
	Price         decimal.Decimal `json:"price"`
}

// DramaUpdateDTO 修改短剧
type DramaUpdateDTO struct {
	Title         *string          `json:"title"`
	CoverURL      *string          `json:"cover_url"`
	Description   *string          `json:"description"`
	CategoryID    *int64           `json:"category_id"`
	Tags          *string          `json:"tags"`
	TotalEpisodes *int             `json:"total_episodes"`
	Status        *int8            `json:"status"`
	IsFree        *int8            `json:"is_free"`
	Price         *decimal.Decimal `json:"price"`
}

// DramaQueryDTO 短剧查询
type DramaQueryDTO struct {
	Page       int    `form:"page" json:"page"`
	Size       int    `form:"size" json:"size"`
	Title      string `form:"title" json:"title"`
	CategoryID int64  `form:"category_id" json:"category_id"`
	Status     *int8  `form:"status" json:"status"` // 指针类型：nil=不筛选，0=未发布，1=已发布，2=已下架
}

// EpisodeCreateDTO 新增集数
type EpisodeCreateDTO struct {
	DramaID   int64  `json:"drama_id" binding:"required"`
	EpisodeNo int    `json:"episode_no" binding:"required"`
	Title     string `json:"title" binding:"max=100"`
	VideoURL  string `json:"video_url" binding:"max=500"`
	Duration  int    `json:"duration"`
	IsFree    int8   `json:"is_free"`
}

// EpisodeUpdateDTO 修改集数（全指针，支持部分更新，避免零值覆盖）
type EpisodeUpdateDTO struct {
	EpisodeNo *int    `json:"episode_no"`
	Title     *string `json:"title"`
	VideoURL  *string `json:"video_url"`
	Duration  *int    `json:"duration"`
	IsFree    *int8   `json:"is_free"`
}

// CategoryDTO 分类
type CategoryDTO struct {
	Name      string `json:"name" binding:"required,max=50"`
	Icon      string `json:"icon" binding:"max=500"`
	SortOrder int    `json:"sort_order"`
	Status    int8   `json:"status"`
}

// StatusUpdateDTO 状态更新（status 仅允许 0/1/2，由 controller 层校验）
// 不使用 binding:"required"：int8 零值 0 是合法状态（未发布），required 会拒绝零值
type StatusUpdateDTO struct {
	Status int8 `json:"status"`
}

// IsValidDramaStatus 校验短剧状态值合法
func IsValidDramaStatus(s int8) bool {
	return s == 0 || s == 1 || s == 2
}

// IsValidFreeFlag 校验免费/付费标志值合法（0=付费 1=免费）
func IsValidFreeFlag(v int8) bool {
	return v == 0 || v == 1
}

// IsValidGender 校验性别值合法（0=未知 1=男 2=女）
func IsValidGender(g int8) bool {
	return g == 0 || g == 1 || g == 2
}

// IsValidUserStatus 校验用户状态值合法（0=禁用 1=正常）
func IsValidUserStatus(s int8) bool {
	return s == 0 || s == 1
}

// UserRegisterDTO 用户注册（需验证码）
type UserRegisterDTO struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Code     string `json:"code" binding:"required,len=6"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
}

// SendCodeDTO 发送验证码
// Type: "register" 或 "reset"
type SendCodeDTO struct {
	Email string `json:"email" binding:"required,email"`
	Type  string `json:"type" binding:"required,oneof=register reset"`
}

// ResetPasswordDTO 重置密码（验证码 + 新密码）
type ResetPasswordDTO struct {
	Email       string `json:"email" binding:"required,email"`
	Code        string `json:"code" binding:"required,len=6"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// UpdateProfileDTO 用户更新个人资料（昵称）
type UpdateProfileDTO struct {
	Nickname *string `json:"nickname"`
}

// AppealSubmitDTO 提交申诉
type AppealSubmitDTO struct {
	Type    string `json:"type" binding:"required"`         // ban/account/other
	Content string `json:"content" binding:"required,min=10,max=2000"` // 申诉内容
	Contact string `json:"contact" binding:"required,max=100"` // 联系方式
}

// AppealQueryDTO 申诉查询（管理后台用）
type AppealQueryDTO struct {
	Page   int   `form:"page" json:"page"`
	Size   int   `form:"size" json:"size"`
	Status *int8 `form:"status" json:"status"` // nil=全部, 0=待处理, 1=已通过, 2=已拒绝
}

// AppealUpdateDTO 管理员处理申诉
type AppealUpdateDTO struct {
	Status int8   `json:"status" binding:"required,oneof=1 2"` // 1=已通过 2=已拒绝，不允许重置为0(待处理)
	Reply  string `json:"reply" binding:"max=2000"`          // 管理员回复，最长2000字
}

// PublishEpisodeDTO 发布时的集数信息
type PublishEpisodeDTO struct {
	EpisodeNo int    `json:"episode_no" binding:"required"`
	Title     string `json:"title" binding:"max=100"`
	VideoURL  string `json:"video_url" binding:"required,max=500"`
	Duration  int    `json:"duration"`
	IsFree    int8   `json:"is_free"`
}

// DramaPublishDTO 批量发布短剧(短剧信息 + 集数列表)
type DramaPublishDTO struct {
	Title         string              `json:"title" binding:"required,max=100"`
	CoverURL      string              `json:"cover_url" binding:"max=500"`
	Description   string              `json:"description" binding:"max=2000"`
	CategoryID    *int64              `json:"category_id"`
	Tags          string              `json:"tags" binding:"max=255"`
	TotalEpisodes int                 `json:"total_episodes"`
	IsFree        int8                `json:"is_free"`
	Price         decimal.Decimal     `json:"price"`
	Episodes      []PublishEpisodeDTO `json:"episodes"`
}

// DramaIDRequest 短剧 ID 请求体（点赞/收藏共用）
type DramaIDRequest struct {
	DramaID int64 `json:"drama_id" binding:"required"`
}

// HistorySaveDTO 保存播放历史
type HistorySaveDTO struct {
	DramaID      int64 `json:"drama_id" binding:"required"`
	EpisodeID    int64 `json:"episode_id" binding:"required"`
	PlayPosition int64 `json:"play_position"`
}

// UserFollowDTO 关注/取关用户
type UserFollowDTO struct {
	FollowUserID int64 `json:"follow_user_id" binding:"required"`
}

// AdminUserCreateDTO 管理员创建用户
type AdminUserCreateDTO struct {
	Email    string `json:"email" binding:"required,email,max=100"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Nickname string `json:"nickname" binding:"max=50"`
	Phone    string `json:"phone" binding:"max=20"`
	Gender   int8   `json:"gender"`
	Status   int8   `json:"status"`
}

// AdminUserUpdateDTO 管理员更新用户（全指针，支持部分更新）
type AdminUserUpdateDTO struct {
	Nickname *string `json:"nickname"`
	Avatar   *string `json:"avatar"`
	Phone    *string `json:"phone"`
	Gender   *int8   `json:"gender"`
	Status   *int8   `json:"status"`
	Password *string `json:"password"`
}

// StatsDTO 管理后台统计数据
type StatsDTO struct {
	UserCount         int64 `json:"user_count"`
	DramaCount        int64 `json:"drama_count"`
	CategoryCount     int64 `json:"category_count"`
	EpisodeCount      int64 `json:"episode_count"`
	MediaCount        int64 `json:"media_count"`
	AppealCount       int64 `json:"appeal_count"`
	PendingAppeal     int64 `json:"pending_appeal"`
	PublishedDrama    int64 `json:"published_drama"`
	TotalPlayCount    int64 `json:"total_play_count"`
	TotalLikeCount    int64 `json:"total_like_count"`
	TotalCollectCount int64 `json:"total_collect_count"`
	NewUserToday      int64 `json:"new_user_today"`
	NewUserThisWeek   int64 `json:"new_user_this_week"`
	VipUserCount      int64 `json:"vip_user_count"`
	OrderCount        int64 `json:"order_count"`
	PaidOrderCount    int64 `json:"paid_order_count"`
	TotalRevenue      string `json:"total_revenue"`
}

// UserDetailDTO 用户详情（含活动统计）
type UserDetailDTO struct {
	LikeCount    int64 `json:"like_count"`
	CollectCount int64 `json:"collect_count"`
	HistoryCount int64 `json:"history_count"`
	FollowCount  int64 `json:"follow_count"`  // 关注了多少人
	FansCount    int64 `json:"fans_count"`    // 粉丝数（被多少人关注）
	AppealCount  int64 `json:"appeal_count"`
}

// ========== VIP 套餐管理 DTO ==========

// VIPPlanDTO VIP套餐创建/更新请求
// DurationType: day(天) / month(月) / year(年)
// Status: 0下架 1上架
func IsValidDurationType(t string) bool {
	return t == "day" || t == "month" || t == "year"
}

func IsValidVIPPlanStatus(s int8) bool {
	return s == 0 || s == 1
}

type VIPPlanDTO struct {
	Name         string `json:"name" binding:"required,max=50"`
	Description  string `json:"description" binding:"max=255"`
	Price        decimal.Decimal `json:"price" binding:"required"`
	OriginalPrice decimal.Decimal `json:"original_price"`
	Duration    int    `json:"duration" binding:"required,min=1"`
	DurationType string `json:"duration_type" binding:"required,oneof=day month year"`
	SortOrder   int    `json:"sort_order"`
	Status      int8   `json:"status"`
}

// VIPPlanUpdateDTO 修改VIP套餐（全指针，支持部分更新）
type VIPPlanUpdateDTO struct {
	Name         *string `json:"name"`
	Description  *string `json:"description"`
	Price        *decimal.Decimal `json:"price"`
	OriginalPrice *decimal.Decimal `json:"original_price"`
	Duration    *int    `json:"duration"`
	DurationType *string `json:"duration_type"`
	SortOrder   *int    `json:"sort_order"`
	Status      *int8   `json:"status"`
}

// ========== 订单管理 DTO ==========

// OrderQueryDTO 订单查询（管理后台用）
// Status: nil=全部, 0=待支付, 1=已支付, 2=已关闭, 3=已退款
// SubjectType: nil=全部, vip=会员, drama=短剧
type OrderQueryDTO struct {
	Page        int    `form:"page" json:"page"`
	Size        int    `form:"size" json:"size"`
	Status      *int8  `form:"status" json:"status"`
	SubjectType *string `form:"subject_type" json:"subject_type"`
	OrderNo     string `form:"order_no" json:"order_no"`
}

// ========== 钻石兑换 DTO ==========

// DiamondExchangeVipDTO 钻石兑换VIP
type DiamondExchangeVipDTO struct {
	Days int `json:"days" binding:"required,min=1,max=365"`
}

// DiamondExchangeDramaDTO 钻石兑换解锁短剧
type DiamondExchangeDramaDTO struct {
	DramaID int64 `json:"drama_id" binding:"required"`
}

// ========== 微信登录 DTO ==========

// WxLoginDTO 微信小程序登录请求
type WxLoginDTO struct {
	Code      string `json:"code" binding:"required"`      // wx.login() 返回的 code
	PhoneCode string `json:"phone_code" binding:"required"` // getPhoneNumber 回调返回的 code
}

// ========== 支付相关 DTO ==========

// CreateOrderDTO 创建订单请求
type CreateOrderDTO struct {
	SubjectType string `json:"subject_type" binding:"required,oneof=vip drama"` // vip / drama
	SubjectID   int64  `json:"subject_id" binding:"required"`                   // VIPPlan.ID 或 Drama.ID
	PayMethod  string `json:"pay_method"`                                    // alipay / wechat，默认 alipay
}

// WxPayParams 微信小程序支付调起参数
type WxPayParams struct {
	TimeStamp string `json:"timeStamp"`
	NonceStr  string `json:"nonceStr"`
	Package   string `json:"package"`
	SignType  string `json:"signType"`
	PaySign   string `json:"paySign"`
}

// CreateOrderResult 创建订单返回（含支付调起参数）
// PayMethod=alipay 时使用 PayString（支付宝 orderInfo）
// PayMethod=wechat 时使用 WxPayParams（微信小程序支付参数）
type CreateOrderResult struct {
	OrderNo     string      `json:"order_no"`     // 订单号
	Amount      string      `json:"amount"`      // 金额(元)
	PayMethod   string      `json:"pay_method"`  // alipay / wechat
	PayString   string      `json:"pay_string"`  // 支付宝SDK调起参数
	WxPayParams *WxPayParams `json:"wx_pay_params,omitempty"` // 微信支付调起参数
}

// OrderStatusResult 订单状态查询返回
type OrderStatusResult struct {
	OrderNo     string `json:"order_no"`
	Status      int8   `json:"status"`       // 0待支付 1已支付 2已关闭 3已退款
	SubjectType string `json:"subject_type"`
	SubjectID   int64  `json:"subject_id"`
}

// ========== 系统配置管理 DTO ==========

// SystemConfigUpdateDTO 更新系统配置
// Value 为字符串类型，后端按配置键语义转型
// diamond_checkin_reward / diamond_vip_per_day / diamond_drama_unlock 均为非负整数
type SystemConfigUpdateDTO struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value" binding:"required"`
}

// ========== 管理员钻石管理 DTO ==========

// AdminDiamondAdjustDTO 管理员调整用户钻石
// Amount: 正数=增加，负数=扣除
// Remark: 调整原因（必填，便于审计）
type AdminDiamondAdjustDTO struct {
	Amount int    `json:"amount" binding:"required"`
	Remark string `json:"remark" binding:"required,min=1,max=100"`
}

// DiamondTransactionQueryDTO 钻石流水查询（管理后台用）
type DiamondTransactionQueryDTO struct {
	Page   int    `form:"page" json:"page"`
	Size   int    `form:"size" json:"size"`
	Type   string `form:"type" json:"type"`         // checkin/vip/drama/admin
	UserID *int64 `form:"user_id" json:"user_id"` // 按用户筛选
}
