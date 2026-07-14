package com.duanju.app.network

import com.google.gson.annotations.SerializedName

// 统一响应
data class ApiResponse<T>(
    val code: Int,
    val message: String,
    val data: T?
)

// 分页结果
data class PageResult<T>(
    val list: List<T>,
    val total: Long,
    val page: Int,
    val size: Int
)

// 分类
data class Category(
    val id: Long,
    val name: String,
    val icon: String?,
    @SerializedName("sort_order") val sortOrder: Int,
    val status: Int
)

// 短剧卡片
data class Drama(
    val id: Long,
    val title: String,
    @SerializedName("cover_url") val coverUrl: String?,
    val description: String?,
    @SerializedName("category_id") val categoryId: Long?,
    val tags: String?,
    @SerializedName("total_episodes") val totalEpisodes: Int,
    @SerializedName("play_count") val playCount: Long,
    @SerializedName("like_count") val likeCount: Long,
    @SerializedName("collect_count") val collectCount: Long,
    val status: Int,
    @SerializedName("is_free") val isFree: Int,
    val price: String?,
    val category: Category?,
    // 已登录用户附带的点赞/收藏/解锁状态
    @SerializedName("is_liked") val isLiked: Boolean = false,
    @SerializedName("is_collected") val isCollected: Boolean = false,
    @SerializedName("is_unlocked") val isUnlocked: Boolean = false
)

// 集数
data class Episode(
    val id: Long,
    @SerializedName("drama_id") val dramaId: Long,
    @SerializedName("episode_no") val episodeNo: Int,
    val title: String?,
    @SerializedName("video_url") val videoUrl: String?,
    val duration: Int,
    @SerializedName("is_free") val isFree: Int,
    @SerializedName("is_unlocked") val isUnlocked: Boolean = true
)

// 用户（与后端 UserInfoDTO 对齐：avatar_url → avatarUrl）
data class User(
    val id: Long,
    val email: String,
    val nickname: String,
    @SerializedName("avatar_url") val avatarUrl: String?,
    @SerializedName("is_vip") val isVip: Boolean = false,
    @SerializedName("vip_expire_time") val vipExpireTime: String? = null,
    val diamonds: Int = 0
)

// 登录请求
data class LoginRequest(
    val email: String,
    val password: String
)

// 注册请求（含验证码）
data class RegisterRequest(
    val email: String,
    val password: String,
    val code: String,
    val nickname: String? = null,
    val phone: String? = null
)

// 发送验证码请求
data class SendCodeRequest(
    val email: String,
    val type: String // "register" 或 "reset"
)

// 重置密码请求
data class ResetPasswordRequest(
    val email: String,
    val code: String,
    @SerializedName("new_password") val newPassword: String
)

// 更新个人资料请求（昵称）
data class UpdateProfileRequest(
    val nickname: String? = null
)

// 申诉请求
data class AppealRequest(
    val type: String,    // ban/account/other
    val content: String,
    val contact: String
)

// 申诉
data class Appeal(
    val id: Long,
    @SerializedName("user_id") val userId: Long,
    val type: String,
    val content: String,
    val contact: String,
    val status: Int,
    val reply: String?,
    @SerializedName("created_at") val createdAt: String?
)

// 登录/注册响应（含 token + user 对象）
data class LoginResponse(
    val token: String,
    val user: User
)

// 点赞/收藏请求体
data class DramaIdRequest(
    @SerializedName("drama_id") val dramaId: Long
)

// 点赞/收藏响应：{ liked: true } / { collected: true }
data class ToggleResult(
    val liked: Boolean? = null,
    val collected: Boolean? = null
)

// 保存播放历史请求
data class HistoryRequest(
    @SerializedName("drama_id") val dramaId: Long,
    @SerializedName("episode_id") val episodeId: Long,
    @SerializedName("play_position") val playPosition: Long = 0
)

// 播放历史项
data class HistoryItem(
    val id: Long,
    @SerializedName("user_id") val userId: Long,
    @SerializedName("drama_id") val dramaId: Long,
    @SerializedName("episode_id") val episodeId: Long,
    @SerializedName("play_position") val playPosition: Long,
    val drama: Drama?
)

// ========== 支付相关 ==========

// VIP套餐
data class VIPPlan(
    val id: Long,
    val name: String,
    val description: String?,
    val price: String,
    @SerializedName("original_price") val originalPrice: String?,
    val duration: Int,
    @SerializedName("duration_type") val durationType: String,
    @SerializedName("sort_order") val sortOrder: Int,
    val status: Int
)

// 创建订单请求
data class CreateOrderRequest(
    @SerializedName("subject_type") val subjectType: String, // vip / drama
    @SerializedName("subject_id") val subjectId: Long
)

// 创建订单响应
data class CreateOrderResult(
    @SerializedName("order_no") val orderNo: String,
    val amount: String,
    @SerializedName("pay_string") val payString: String
)

// 订单状态响应
data class OrderStatusResult(
    @SerializedName("order_no") val orderNo: String,
    val status: Int,
    @SerializedName("subject_type") val subjectType: String,
    @SerializedName("subject_id") val subjectId: Long
)

// 签到结果响应
data class CheckInResult(
    @SerializedName("sign_date") val signDate: String,
    val continuous: Int,
    @SerializedName("total_days") val totalDays: Int,
    val diamonds: Int = 0
)

// 签到状态响应
data class CheckInStatus(
    @SerializedName("checked_today") val checkedToday: Boolean,
    val continuous: Int,
    @SerializedName("total_days") val totalDays: Int,
    @SerializedName("recent_dates") val recentDates: List<String> = emptyList(),
    val diamonds: Int = 0
)

// ========== 钻石兑换相关 ==========

// 钻石余额及兑换比率
data class DiamondBalance(
    val diamonds: Int,
    @SerializedName("vip_per_day") val vipPerDay: Int,
    @SerializedName("drama_unlock_cost") val dramaUnlockCost: Int,
    @SerializedName("checkin_reward") val checkinReward: Int
)

// 钻石兑换VIP请求
data class ExchangeVipRequest(
    val days: Int
)

// 钻石兑换解锁短剧请求
data class ExchangeDramaRequest(
    @SerializedName("drama_id") val dramaId: Long
)

// 钻石变动记录
data class DiamondTransaction(
    val id: Long,
    @SerializedName("user_id") val userId: Long,
    val amount: Int,
    val type: String,
    val remark: String?,
    @SerializedName("ref_id") val refId: Long?,
    @SerializedName("created_at") val createdAt: String?
)
