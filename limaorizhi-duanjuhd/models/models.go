package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Category 分类
type Category struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:50;not null" json:"name"`
	Icon      string    `gorm:"size:500" json:"icon"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	Status    int8      `gorm:"default:1" json:"status"` // 0禁用 1正常
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Category) TableName() string { return "categories" }

// User 用户
type User struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username      string     `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Email         *string    `gorm:"size:100;uniqueIndex" json:"email"` // 邮箱登录用，可空
	Nickname      string     `gorm:"size:50" json:"nickname"`
	Avatar        string     `gorm:"size:500" json:"avatar"`
	Phone         *string    `gorm:"size:20;uniqueIndex" json:"phone"`
	OpenID        *string    `gorm:"size:64;index" json:"-"`   // 微信 openid，用于微信支付
	Password      string     `gorm:"size:255;not null" json:"-"` // json:"-" 不返回密码
	Gender        int8       `gorm:"default:0" json:"gender"`    // 0未知 1男 2女
	Status        int8       `gorm:"default:1;index" json:"status"`    // 0禁用 1正常
	VipExpireTime *time.Time `gorm:"index" json:"vip_expire_time"`
	Diamonds      int        `gorm:"default:0" json:"diamonds"` // 钻石余额（签到获取，可兑换VIP/解锁短剧）

	// 运行时字段（不入库）：是否为VIP
	IsVip bool `gorm:"-" json:"is_vip,omitempty"`
	CreatedAt     time.Time  `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (User) TableName() string { return "users" }

// Drama 短剧
type Drama struct {
	ID           int64           `gorm:"primaryKey;autoIncrement" json:"id"`
	Title        string          `gorm:"size:100;not null" json:"title"`
	CoverURL     string          `gorm:"size:500" json:"cover_url"`
	Description  string          `gorm:"type:text" json:"description"`
	CategoryID   *int64          `gorm:"index" json:"category_id"`
	Tags         string          `gorm:"size:255" json:"tags"`
	TotalEpisodes int            `gorm:"default:0" json:"total_episodes"`
	PlayCount    int64           `gorm:"default:0" json:"play_count"`
	LikeCount    int64           `gorm:"default:0" json:"like_count"`
	CollectCount int64           `gorm:"default:0" json:"collect_count"`
	Status       int8            `gorm:"default:0;index" json:"status"` // 0未发布 1已发布 2下架
	IsFree       int8            `gorm:"default:1" json:"is_free"`       // 0付费 1免费
	Price        decimal.Decimal `gorm:"type:decimal(10,2);default:0" json:"price"`
	CreatedAt    time.Time       `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt    time.Time       `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联
	Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Episodes []Episode `gorm:"foreignKey:DramaID" json:"episodes,omitempty"`

	// 运行时字段（不入库）：当前用户是否已点赞/收藏/解锁
	IsLiked     bool `gorm:"-" json:"is_liked,omitempty"`
	IsCollected bool `gorm:"-" json:"is_collected,omitempty"`
	IsUnlocked  bool `gorm:"-" json:"is_unlocked,omitempty"`
}

func (Drama) TableName() string { return "dramas" }

// Episode 集数
type Episode struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	DramaID   int64     `gorm:"not null;index;uniqueIndex:uk_drama_episode" json:"drama_id"`
	EpisodeNo int       `gorm:"not null;uniqueIndex:uk_drama_episode" json:"episode_no"`
	Title     string    `gorm:"size:100" json:"title"`
	VideoURL  string    `gorm:"size:500" json:"video_url"`
	Duration  int       `json:"duration"`              // 时长(秒)
	IsFree    int8      `gorm:"default:1" json:"is_free"` // 0付费 1免费
	CreatedAt time.Time `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// 运行时字段（不入库）：当前用户是否已解锁此集
	IsUnlocked bool `gorm:"-" json:"is_unlocked,omitempty"`
}

func (Episode) TableName() string { return "episodes" }

// UserFollow 用户关注
type UserFollow struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       int64     `gorm:"not null;uniqueIndex:uk_follow" json:"user_id"`
	FollowUserID int64     `gorm:"not null;uniqueIndex:uk_follow" json:"follow_user_id"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`

	// 关联
	User       *User `gorm:"foreignKey:UserID" json:"-"`
	FollowUser *User `gorm:"foreignKey:FollowUserID" json:"-"`
}

func (UserFollow) TableName() string { return "user_follows" }

// PlayHistory 播放历史
type PlayHistory struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       int64     `gorm:"not null;uniqueIndex:uk_history" json:"user_id"`
	DramaID      int64     `gorm:"not null;uniqueIndex:uk_history" json:"drama_id"`
	EpisodeID    int64     `gorm:"not null" json:"episode_id"`
	PlayPosition int64     `gorm:"default:0" json:"play_position"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联
	Drama *Drama `gorm:"foreignKey:DramaID" json:"drama,omitempty"`
}

func (PlayHistory) TableName() string { return "play_histories" }

// Admin 管理员
type Admin struct {
	ID             int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username       string    `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Password       string    `gorm:"size:255;not null" json:"-"`
	Role           string    `gorm:"size:20;default:admin" json:"role"`
	PasswordVersion int      `gorm:"default:0" json:"-"` // 密码版本，改密码后递增使旧 token 失效
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Admin) TableName() string { return "admins" }

// UserLike 用户点赞
type UserLike struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;uniqueIndex:uk_like" json:"user_id"`
	DramaID   int64     `gorm:"not null;uniqueIndex:uk_like" json:"drama_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (UserLike) TableName() string { return "user_likes" }

// UserCollect 用户收藏
type UserCollect struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;uniqueIndex:uk_collect" json:"user_id"`
	DramaID   int64     `gorm:"not null;uniqueIndex:uk_collect" json:"drama_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (UserCollect) TableName() string { return "user_collects" }

// Media 媒体文件（图片/视频）
type Media struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Filename     string    `gorm:"size:255;not null" json:"filename"`      // 存储文件名
	OriginalName string    `gorm:"size:255" json:"original_name"`          // 原始文件名
	URL          string    `gorm:"size:500;not null" json:"url"`           // 访问URL
	Type         string    `gorm:"size:10;not null;index" json:"type"`     // image / video
	Size         int64     `gorm:"not null" json:"size"`                   // 文件大小(字节)
	MimeType     string    `gorm:"size:100" json:"mime_type"`              // MIME类型
	SubDir       string    `gorm:"size:50" json:"sub_dir"`                 // 子目录 covers/videos
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Media) TableName() string { return "medias" }

// Appeal 用户申诉
// Type: ban(账号封禁) / account(账号异常) / other(其他)
// Status: 0待处理 1已通过 2已拒绝
type Appeal struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;index" json:"user_id"`
	Type      string    `gorm:"size:20;not null" json:"type"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Contact   string    `gorm:"size:100;not null" json:"contact"`
	Status    int8      `gorm:"default:0;index" json:"status"`
	Reply     string    `gorm:"type:text" json:"reply"`
	CreatedAt time.Time `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Appeal) TableName() string { return "appeals" }

// VIPPlan VIP套餐
// DurationType: day(天) / month(月) / year(年)
type VIPPlan struct {
	ID          int64            `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string            `gorm:"size:50;not null" json:"name"`            // 套餐名称
	Description string            `gorm:"size:255" json:"description"`             // 套餐描述
	Price       decimal.Decimal   `gorm:"type:decimal(10,2);not null" json:"price"` // 价格(元)
	OriginalPrice decimal.Decimal `gorm:"type:decimal(10,2)" json:"original_price"` // 原价(用于划线展示)
	Duration   int               `gorm:"not null" json:"duration"`                 // 时长数值
	DurationType string           `gorm:"size:10;not null" json:"duration_type"`     // day/month/year
	SortOrder   int               `gorm:"default:0" json:"sort_order"`              // 排序
	Status      int8              `gorm:"default:1" json:"status"`                 // 0下架 1上架
	CreatedAt   time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

func (VIPPlan) TableName() string { return "vip_plans" }

// Order 订单
// SubjectType: vip(VIP会员) / drama(整剧解锁)
// Status: 0待支付 1已支付(成功) 2已关闭(超时/取消) 3已退款
type Order struct {
	OrderNo      string          `gorm:"size:64;primaryKey" json:"order_no"`           // 订单号(唯一)
	UserID       int64           `gorm:"not null;index" json:"user_id"`               // 用户ID
	SubjectType  string          `gorm:"size:20;not null;index" json:"subject_type"`   // vip / drama
	SubjectID    int64           `gorm:"index" json:"subject_id"`                      // VIPPlan.ID 或 Drama.ID
	SubjectName string          `gorm:"size:100" json:"subject_name"`                 // 商品名称快照
	Amount       decimal.Decimal `gorm:"type:decimal(10,2);not null" json:"amount"`    // 支付金额(元)
	PayMethod    string          `gorm:"size:20;default:alipay" json:"pay_method"`    // 支付方式
	Status       int8            `gorm:"default:0;index" json:"status"`                // 0待支付 1已支付 2已关闭 3已退款
	AlipayTradeNo string         `gorm:"size:64" json:"alipay_trade_no"`               // 支付宝交易号
	PaidAt       *time.Time      `gorm:"index" json:"paid_at"`                          // 支付时间
	CreatedAt    time.Time       `gorm:"autoCreateTime;index" json:"created_at"`
	UpdatedAt    time.Time       `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Order) TableName() string { return "orders" }

// UserUnlock 用户解锁记录
// UnlockType: vip(VIP期间解锁) / drama(永久整剧解锁)
// drama 类型为永久解锁，VIP 类型在 VIP 过期后自动失效
// 同一用户同一短剧的 drama 类型只允许一条记录(uniqueIndex)
type UserUnlock struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"not null;uniqueIndex:uk_unlock" json:"user_id"`
	DramaID    int64     `gorm:"not null;uniqueIndex:uk_unlock" json:"drama_id"`
	UnlockType string    `gorm:"size:20;not null" json:"unlock_type"` // vip / drama
	OrderNo    string    `gorm:"size:64" json:"order_no"`            // 关联订单号
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`

	// 关联
	Drama *Drama `gorm:"foreignKey:DramaID" json:"drama,omitempty"`
}

func (UserUnlock) TableName() string { return "user_unlocks" }

// CheckIn 用户打卡签到记录
// 每用户每天仅一条记录，由唯一索引 uk_checkin 保证
// Continuous 为连续签到天数：昨天有签到则+1，否则重置为1
type CheckIn struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"not null;uniqueIndex:uk_checkin" json:"user_id"`
	SignDate   string    `gorm:"size:10;not null;uniqueIndex:uk_checkin;index" json:"sign_date"` // YYYY-MM-DD
	Continuous int       `gorm:"default:1" json:"continuous"`                                // 连续签到天数
	CreatedAt  time.Time `gorm:"autoCreateTime;index" json:"created_at"`
}

func (CheckIn) TableName() string { return "check_ins" }

// DiamondTransaction 钻石变动记录
// Type: checkin(签到获取) / vip(兑换会员) / drama(兑换解锁) / admin(管理员调整)
// Amount: 正数=获取，负数=消费
// Remark: 变动说明
// RefID: 关联ID（如签到记录ID、订单号对应的VIPPlan.ID或Drama.ID）
type DiamondTransaction struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;index" json:"user_id"`
	Amount    int       `gorm:"not null" json:"amount"`              // 正=获取，负=消费
	Type     string    `gorm:"size:20;not null;index" json:"type"`  // checkin/vip/drama/admin
	Remark    string     `gorm:"size:100" json:"remark"`             // 变动说明
	RefID     int64     `gorm:"index" json:"ref_id"`                 // 关联ID（签到记录ID/VIPPlan.ID/Drama.ID）
	CreatedAt time.Time `gorm:"autoCreateTime;index" json:"created_at"`

	// 关联
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (DiamondTransaction) TableName() string { return "diamond_transactions" }

// SystemConfig 系统配置（键值对，运行时可修改）
// Key: 配置键名（如 diamond_checkin_reward、diamond_vip_per_day、diamond_drama_unlock）
// Value: 配置值（字符串存储，使用时按需转型）
type SystemConfig struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Key       string    `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Value     string    `gorm:"size:500;not null" json:"value"`
	Remark    string    `gorm:"size:200" json:"remark"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (SystemConfig) TableName() string { return "system_configs" }
