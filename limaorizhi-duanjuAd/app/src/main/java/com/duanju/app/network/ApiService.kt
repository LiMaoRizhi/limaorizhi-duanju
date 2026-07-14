package com.duanju.app.network

import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.Multipart
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query
import okhttp3.MultipartBody

interface ApiService {

    // 邮箱登录（App 端主入口）
    @POST("api/auth/login")
    suspend fun login(@Body req: LoginRequest): ApiResponse<LoginResponse>

    // 邮箱注册
    @POST("api/auth/register")
    suspend fun register(@Body req: RegisterRequest): ApiResponse<LoginResponse>

    // 发送验证码
    @POST("api/auth/send-code")
    suspend fun sendCode(@Body req: SendCodeRequest): ApiResponse<Unit>

    // 重置密码
    @POST("api/auth/reset-password")
    suspend fun resetPassword(@Body req: ResetPasswordRequest): ApiResponse<Unit>

    // 当前用户信息
    @GET("api/user/info")
    suspend fun getUserInfo(): ApiResponse<User>

    // 更新个人资料（昵称）
    @PUT("api/user/profile")
    suspend fun updateProfile(@Body req: UpdateProfileRequest): ApiResponse<User>

    // 上传用户头像
    @Multipart
    @POST("api/user/avatar")
    suspend fun uploadAvatar(@Part file: MultipartBody.Part): ApiResponse<User>

    // 短剧列表（按分类筛选 + 标题搜索，只返回已发布）
    @GET("api/dramas")
    suspend fun getDramas(
        @Query("category_id") categoryId: Long? = null,
        @Query("title") title: String? = null,
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<Drama>>

    // 推荐短剧列表（已登录会附带 is_liked 状态）
    @GET("api/dramas/recommend")
    suspend fun getRecommendDramas(
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<Drama>>

    // 关注短剧列表
    @GET("api/dramas/following")
    suspend fun getFollowingDramas(
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<Drama>>

    // 短剧详情
    @GET("api/dramas/{id}")
    suspend fun getDramaDetail(
        @Path("id") id: Long
    ): ApiResponse<Drama>

    // 集数列表
    @GET("api/dramas/{id}/episodes")
    suspend fun getDramaEpisodes(
        @Path("id") id: Long
    ): ApiResponse<List<Episode>>

    // 分类列表
    @GET("api/categories")
    suspend fun getCategories(): ApiResponse<List<Category>>

    // 记录播放（增加播放计数 + 可选保存播放历史）
    @POST("api/dramas/{id}/play")
    suspend fun recordPlay(@Path("id") id: Long, @Body req: HistoryRequest): ApiResponse<Unit>

    // ========== 用户互动 ==========

    // 点赞/取消点赞
    @POST("api/user/like")
    suspend fun toggleLike(@Body req: DramaIdRequest): ApiResponse<ToggleResult>

    // 收藏/取消收藏
    @POST("api/user/collect")
    suspend fun toggleCollect(@Body req: DramaIdRequest): ApiResponse<ToggleResult>

    // 我的收藏列表
    @GET("api/user/collects")
    suspend fun getCollects(
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<Drama>>

    // 我的点赞列表
    @GET("api/user/likes")
    suspend fun getLikes(
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<Drama>>

    // 保存播放历史
    @POST("api/user/history")
    suspend fun saveHistory(@Body req: HistoryRequest): ApiResponse<Unit>

    // 播放历史列表
    @GET("api/user/history")
    suspend fun getHistory(
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<HistoryItem>>

    // 获取某短剧的播放历史（用于恢复播放进度）
    @GET("api/user/history/{dramaId}")
    suspend fun getHistoryByDrama(
        @Path("dramaId") dramaId: Long
    ): ApiResponse<HistoryItem?>

    // 付费短剧列表
    @GET("api/dramas/paid")
    suspend fun getPaidDramas(
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<Drama>>

    // 提交申诉
    @POST("api/user/appeal")
    suspend fun submitAppeal(@Body req: AppealRequest): ApiResponse<Appeal>

    // ========== 支付相关 ==========

    // VIP套餐列表（公开接口）
    @GET("api/vip/plans")
    suspend fun getVIPPlans(): ApiResponse<List<VIPPlan>>

    // 创建支付订单
    @POST("api/payment/order")
    suspend fun createOrder(@Body req: CreateOrderRequest): ApiResponse<CreateOrderResult>

    // 查询订单状态
    @GET("api/payment/order/{order_no}")
    suspend fun queryOrderStatus(@Path("order_no") orderNo: String): ApiResponse<OrderStatusResult>

    // 查询签到状态
    @GET("api/user/check-in/status")
    suspend fun getCheckInStatus(): ApiResponse<CheckInStatus>

    // 打卡签到
    @POST("api/user/check-in")
    suspend fun checkIn(): ApiResponse<CheckInResult>

    // ========== 钻石兑换相关 ==========

    // 查询钻石余额及兑换比率
    @GET("api/user/diamond/balance")
    suspend fun getDiamondBalance(): ApiResponse<DiamondBalance>

    // 钻石兑换VIP会员
    @POST("api/diamond/exchange-vip")
    suspend fun exchangeVipWithDiamonds(@Body req: ExchangeVipRequest): ApiResponse<User>

    // 钻石兑换解锁短剧
    @POST("api/diamond/exchange-drama")
    suspend fun exchangeDramaWithDiamonds(@Body req: ExchangeDramaRequest): ApiResponse<User>

    // 钻石变动记录
    @GET("api/user/diamond/history")
    suspend fun getDiamondHistory(
        @Query("page") page: Int = 1,
        @Query("size") size: Int = 20
    ): ApiResponse<PageResult<DiamondTransaction>>
}