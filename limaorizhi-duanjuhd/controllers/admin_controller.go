package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"duanjuhouduan/config"
	"duanjuhouduan/dto"
	"duanjuhouduan/middleware"
	"duanjuhouduan/services"
	"duanjuhouduan/utils"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var dramaService = &services.DramaService{}
var episodeService = &services.EpisodeService{}
var categoryService = &services.CategoryService{}
var adminService = &services.AdminService{}
var userService = &services.UserService{}
var interactionService = &services.UserInteractionService{}
var emailService = services.GetEmailService()
var appealService = services.GetAppealService()
var statsService = services.GetStatsService()
var checkInService = &services.CheckInService{}
var systemConfigService = &services.SystemConfigService{}

// parsePageParams 从查询参数解析分页，带上限保护
// 统一委托给 services.NormalizePagination，消除 controller/service 重复逻辑
func parsePageParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	return services.NormalizePagination(page, size)
}

const adminCookieName = "admin_token"

// ========== 管理员认证 ==========

func AdminLogin(c *gin.Context) {
	var d dto.LoginDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	result, err := adminService.Login(d)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	// 管理员 token 包含密码版本，改密码后旧 token 自动失效
	token, err := utils.GenerateAdminToken(result.UserID, result.Username, result.PasswordVersion)
	if err != nil {
		utils.InternalError(c, "生成token失败")
		return
	}

	// 设置 httpOnly Cookie：前端无法通过 XSS 读取 token
	maxAge := config.AppConf.JWTExpire * 3600
	secure := config.AppConf.GinMode == "release"
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(adminCookieName, token, maxAge, "/", "", secure, true)

	result.Token = token
	utils.Success(c, result)
}

// AdminMe 返回当前登录管理员信息（前端刷新页面后恢复会话用）
func AdminMe(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "未登录")
		return
	}
	utils.Success(c, gin.H{
		"username": user.Username,
		"role":     user.Role,
	})
}

// AdminLogout 清除管理员 Cookie
func AdminLogout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	// secure 标志须与登录时一致（release 模式下为 true），否则浏览器会拒绝删除 Cookie
	secure := config.AppConf.GinMode == "release"
	c.SetCookie(adminCookieName, "", -1, "/", "", secure, true)
	utils.Success(c, nil)
}

// ========== 短剧管理 ==========

func AdminDramaList(c *gin.Context) {
	var q dto.DramaQueryDTO
	if err := c.ShouldBindQuery(&q); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	// 统一使用 NormalizePagination 兜底
	q.Page, q.Size = services.NormalizePagination(q.Page, q.Size)

	dramas, total, err := dramaService.List(q)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, dramas, total, q.Page, q.Size)
}

func AdminDramaGet(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	drama, err := dramaService.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "短剧不存在")
		} else {
			utils.InternalError(c, "查询失败")
		}
		return
	}

	utils.Success(c, drama)
}

func AdminDramaCreate(c *gin.Context) {
	var d dto.DramaCreateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 校验枚举值
	if !dto.IsValidDramaStatus(d.Status) {
		utils.BadRequest(c, "status 仅支持 0(未发布)/1(已发布)/2(下架)")
		return
	}
	if !dto.IsValidFreeFlag(d.IsFree) {
		utils.BadRequest(c, "is_free 仅支持 0(付费)/1(免费)")
		return
	}

	if err := dramaService.Create(d); err != nil {
		log.Printf("AdminDramaCreate error: %v", err)
		utils.InternalError(c, "创建失败")
		return
	}

	utils.Success(c, nil)
}

func AdminDramaUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var d dto.DramaUpdateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := dramaService.Update(id, d); err != nil {
		// 空更新属客户端错误，应返回 400 而非 500
		if errors.Is(err, services.ErrNoFieldsToUpdate) {
			utils.BadRequest(c, err.Error())
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "短剧不存在")
			return
		}
		log.Printf("AdminDramaUpdate error: %v", err)
		utils.InternalError(c, "更新失败")
		return
	}

	utils.Success(c, nil)
}

func AdminDramaDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	if err := dramaService.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "短剧不存在")
			return
		}
		log.Printf("AdminDramaDelete error: %v", err)
		utils.InternalError(c, "删除失败")
		return
	}

	utils.Success(c, nil)
}

func AdminDramaUpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var d dto.StatusUpdateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if !dto.IsValidDramaStatus(d.Status) {
		utils.BadRequest(c, "status 仅支持 0(未发布)/1(已发布)/2(下架)")
		return
	}

	if err := dramaService.UpdateStatus(id, d.Status); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "短剧不存在")
			return
		}
		utils.InternalError(c, "更新状态失败")
		return
	}

	utils.Success(c, nil)
}

// AdminDramaPublish 批量发布短剧(创建短剧+集数,一步发布)
// POST /admin/dramas/publish
func AdminDramaPublish(c *gin.Context) {
	var d dto.DramaPublishDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if len(d.Episodes) == 0 {
		utils.BadRequest(c, "至少需要一集视频")
		return
	}

	// 校验枚举值
	if !dto.IsValidFreeFlag(d.IsFree) {
		utils.BadRequest(c, "is_free 仅支持 0(付费)/1(免费)")
		return
	}
	for _, ep := range d.Episodes {
		if !dto.IsValidFreeFlag(ep.IsFree) {
			utils.BadRequest(c, "集数 is_free 仅支持 0(付费)/1(免费)")
			return
		}
	}

	// 自动设置总集数
	if d.TotalEpisodes == 0 {
		d.TotalEpisodes = len(d.Episodes)
	}

	drama, err := dramaService.Publish(d)
	if err != nil {
		log.Printf("AdminDramaPublish error: %v", err)
		utils.InternalError(c, "发布失败")
		return
	}

	utils.Success(c, drama)
}

// ========== 集数管理 ==========

func AdminEpisodeList(c *gin.Context) {
	dramaID, err := strconv.ParseInt(c.Param("dramaId"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的短剧ID")
		return
	}

	episodes, err := episodeService.ListByDramaID(dramaID)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.Success(c, episodes)
}

func AdminEpisodeCreate(c *gin.Context) {
	var d dto.EpisodeCreateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 显式校验 DramaID > 0（binding:"required" 对 int64 零值不生效）
	if d.DramaID <= 0 {
		utils.BadRequest(c, "drama_id 必须大于 0")
		return
	}
	if d.EpisodeNo <= 0 {
		utils.BadRequest(c, "episode_no 必须大于 0")
		return
	}
	if !dto.IsValidFreeFlag(d.IsFree) {
		utils.BadRequest(c, "is_free 仅支持 0(付费)/1(免费)")
		return
	}

	if err := episodeService.Create(d); err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
			return
		}
		log.Printf("AdminEpisodeCreate error: %v", err)
		utils.InternalError(c, "创建失败")
		return
	}

	utils.Success(c, nil)
}

func AdminEpisodeUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var d dto.EpisodeUpdateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := episodeService.Update(id, d); err != nil {
		if errors.Is(err, services.ErrNoFieldsToUpdate) {
			utils.BadRequest(c, err.Error())
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "集数不存在")
			return
		}
		log.Printf("AdminEpisodeUpdate error: %v", err)
		utils.InternalError(c, "更新失败")
		return
	}

	utils.Success(c, nil)
}

func AdminEpisodeDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	if err := episodeService.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "集数不存在")
			return
		}
		log.Printf("AdminEpisodeDelete error: %v", err)
		utils.InternalError(c, "删除失败")
		return
	}

	utils.Success(c, nil)
}

// ========== 分类管理 ==========

func AdminCategoryList(c *gin.Context) {
	categories, err := categoryService.ListAll()
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	utils.Success(c, categories)
}

func AdminCategoryCreate(c *gin.Context) {
	var d dto.CategoryDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := categoryService.Create(d); err != nil {
		utils.InternalError(c, "创建失败")
		return
	}

	utils.Success(c, nil)
}

func AdminCategoryUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var d dto.CategoryDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := categoryService.Update(id, d); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "分类不存在")
			return
		}
		log.Printf("AdminCategoryUpdate error: %v", err)
		utils.InternalError(c, "更新失败")
		return
	}

	utils.Success(c, nil)
}

func AdminCategoryDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	if err := categoryService.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "分类不存在")
			return
		}
		log.Printf("AdminCategoryDelete error: %v", err)
		utils.InternalError(c, "删除失败")
		return
	}

	utils.Success(c, nil)
}

// ========== 用户管理 ==========

func AdminUserList(c *gin.Context) {
	page, size := parsePageParams(c)
	keyword := strings.TrimSpace(c.Query("keyword"))

	users, total, err := adminService.List(page, size, keyword)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, users, total, page, size)
}

func AdminUserCreate(c *gin.Context) {
	var d dto.AdminUserCreateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 校验枚举值
	if !dto.IsValidGender(d.Gender) {
		utils.BadRequest(c, "gender 仅支持 0(未知)/1(男)/2(女)")
		return
	}
	if !dto.IsValidUserStatus(d.Status) {
		utils.BadRequest(c, "status 仅支持 0(禁用)/1(正常)")
		return
	}

	if err := adminService.Create(d); err != nil {
		log.Printf("AdminUserCreate error: %v", err)
		utils.InternalError(c, "创建失败")
		return
	}

	utils.Success(c, nil)
}

func AdminUserUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var d dto.AdminUserUpdateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	// 校验枚举值（仅对提供的字段校验，与 AdminUserCreate 保持一致）
	if d.Gender != nil && !dto.IsValidGender(*d.Gender) {
		utils.BadRequest(c, "gender 仅支持 0(未知)/1(男)/2(女)")
		return
	}
	if d.Status != nil && !dto.IsValidUserStatus(*d.Status) {
		utils.BadRequest(c, "status 仅支持 0(禁用)/1(正常)")
		return
	}

	if err := adminService.Update(id, d); err != nil {
		if errors.Is(err, services.ErrNoFieldsToUpdate) {
			utils.BadRequest(c, err.Error())
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "用户不存在")
			return
		}
		log.Printf("AdminUserUpdate error: %v", err)
		utils.InternalError(c, "更新失败")
		return
	}

	utils.Success(c, nil)
}

func AdminUserDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	if err := adminService.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "用户不存在")
			return
		}
		log.Printf("AdminUserDelete error: %v", err)
		utils.InternalError(c, "删除失败")
		return
	}

	utils.Success(c, nil)
}

// ========== 统计 ==========

// AdminStats 获取全量统计数据
// GET /admin/stats
func AdminStats(c *gin.Context) {
	stats, err := statsService.GetStats()
	if err != nil {
		log.Printf("AdminStats error: %v", err)
		utils.InternalError(c, "统计查询失败")
		return
	}
	utils.Success(c, stats)
}

// AdminUserDetail 获取用户详情（含活动统计）
// GET /admin/users/:id/detail
func AdminUserDetail(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	user, detail, err := statsService.GetUserDetail(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "用户不存在")
			return
		}
		utils.InternalError(c, "查询失败")
		return
	}

	// 合并 user 和 detail 为一个响应对象
	result := gin.H{
		"id":              user.ID,
		"username":        user.Username,
		"email":           user.Email,
		"nickname":        user.Nickname,
		"avatar":          user.Avatar,
		"phone":           user.Phone,
		"gender":          user.Gender,
		"status":          user.Status,
		"vip_expire_time": user.VipExpireTime,
		"created_at":      user.CreatedAt,
		"updated_at":      user.UpdatedAt,
		"like_count":      detail.LikeCount,
		"collect_count":   detail.CollectCount,
		"history_count":   detail.HistoryCount,
		"follow_count":    detail.FollowCount,
		"fans_count":      detail.FansCount,
		"appeal_count":    detail.AppealCount,
	}

	utils.Success(c, result)
}

// ========== 申诉管理 ==========

// AdminAppealList 申诉列表
// GET /admin/appeals
func AdminAppealList(c *gin.Context) {
	page, size := parsePageParams(c)
	statusStr := c.Query("status")

	var status *int8
	if statusStr != "" {
		s, err := strconv.ParseInt(statusStr, 10, 8)
		if err == nil {
			ss := int8(s)
			status = &ss
		}
	}

	q := dto.AppealQueryDTO{
		Page:   page,
		Size:   size,
		Status: status,
	}

	appeals, total, err := appealService.List(q)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, appeals, total, page, size)
}

// AdminAppealUpdate 处理申诉
// PUT /admin/appeals/:id
func AdminAppealUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var d dto.AppealUpdateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := appealService.UpdateStatus(id, d.Status, d.Reply); err != nil {
		if errors.Is(err, services.ErrAppealNotFound) {
			utils.NotFound(c, err.Error())
			return
		}
		log.Printf("AdminAppealUpdate error: %v", err)
		utils.InternalError(c, "处理失败")
		return
	}

	utils.Success(c, nil)
}

// ========== VIP 套餐管理 ==========

// AdminVIPPlanList VIP套餐列表（含已下架）
// GET /admin/vip/plans
func AdminVIPPlanList(c *gin.Context) {
	plans, err := vipPlanService.ListAll()
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	utils.Success(c, plans)
}

// AdminVIPPlanCreate 创建VIP套餐
// POST /admin/vip/plans
func AdminVIPPlanCreate(c *gin.Context) {
	var d dto.VIPPlanDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	if !dto.IsValidVIPPlanStatus(d.Status) {
		utils.BadRequest(c, "status 仅支持 0(下架)/1(上架)")
		return
	}
	// 价格必须为正数，防止 0 元或负价格套餐
	if d.Price.LessThanOrEqual(decimal.Zero) {
		utils.BadRequest(c, "价格必须大于 0")
		return
	}
	if err := vipPlanService.Create(d); err != nil {
		log.Printf("AdminVIPPlanCreate error: %v", err)
		utils.InternalError(c, "创建失败")
		return
	}
	utils.Success(c, nil)
}

// AdminVIPPlanUpdate 更新VIP套餐
// PUT /admin/vip/plans/:id
func AdminVIPPlanUpdate(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}
	var d dto.VIPPlanUpdateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}
	if d.DurationType != nil && !dto.IsValidDurationType(*d.DurationType) {
		utils.BadRequest(c, "duration_type 仅支持 day/month/year")
		return
	}
	if d.Status != nil && !dto.IsValidVIPPlanStatus(*d.Status) {
		utils.BadRequest(c, "status 仅支持 0(下架)/1(上架)")
		return
	}
	// 时长必须为正数，防止 0 或负值导致 VIP 立即过期
	if d.Duration != nil && *d.Duration <= 0 {
		utils.BadRequest(c, "时长必须大于 0")
		return
	}
	// 价格必须为正数（如果提供了的话）
	if d.Price != nil && d.Price.LessThanOrEqual(decimal.Zero) {
		utils.BadRequest(c, "价格必须大于 0")
		return
	}
	if err := vipPlanService.Update(id, d); err != nil {
		if errors.Is(err, services.ErrNoFieldsToUpdate) {
			utils.BadRequest(c, err.Error())
			return
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "套餐不存在")
			return
		}
		log.Printf("AdminVIPPlanUpdate error: %v", err)
		utils.InternalError(c, "更新失败")
		return
	}
	utils.Success(c, nil)
}

// AdminVIPPlanDelete 删除VIP套餐
// DELETE /admin/vip/plans/:id
func AdminVIPPlanDelete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}
	if err := vipPlanService.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "套餐不存在")
			return
		}
		// 业务错误（如存在待支付订单）返回 400 而非 500
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
			return
		}
		log.Printf("AdminVIPPlanDelete error: %v", err)
		utils.InternalError(c, "删除失败")
		return
	}
	utils.Success(c, nil)
}

// ========== 订单管理 ==========

// AdminOrderList 订单列表（支持状态/类型/订单号筛选）
// GET /admin/orders
func AdminOrderList(c *gin.Context) {
	var q dto.OrderQueryDTO
	if err := c.ShouldBindQuery(&q); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	q.Page, q.Size = services.NormalizePagination(q.Page, q.Size)
	orders, total, err := orderService.ListForAdmin(q)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	utils.SuccessWithPage(c, orders, total, q.Page, q.Size)
}

// ========== 系统配置管理 ==========

// AdminConfigList 获取系统配置列表
// GET /admin/config
func AdminConfigList(c *gin.Context) {
	configs, err := systemConfigService.GetAll()
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	utils.Success(c, configs)
}

// AdminConfigUpdate 更新系统配置
// PUT /admin/config
func AdminConfigUpdate(c *gin.Context) {
	var d dto.SystemConfigUpdateDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := systemConfigService.Update(d.Key, d.Value); err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
			return
		}
		log.Printf("AdminConfigUpdate error: %v", err)
		utils.InternalError(c, "更新失败")
		return
	}

	utils.SuccessWithMessage(c, "配置已更新", nil)
}

// ========== 钻石管理 ==========

// AdminDiamondTransactions 钻石变动流水（全局/按用户/按类型筛选）
// GET /admin/diamonds/transactions
func AdminDiamondTransactions(c *gin.Context) {
	var q dto.DiamondTransactionQueryDTO
	if err := c.ShouldBindQuery(&q); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	records, total, err := diamondService.AdminListTransactions(q.Page, q.Size, q.Type, q.UserID)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	page, size := services.NormalizePagination(q.Page, q.Size)
	utils.SuccessWithPage(c, records, total, page, size)
}

// AdminDiamondAdjust 管理员调整用户钻石
// POST /admin/users/:id/diamonds
func AdminDiamondAdjust(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	var d dto.AdminDiamondAdjustDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: " + err.Error())
		return
	}

	if err := diamondService.AdminAdjust(id, d.Amount, d.Remark); err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
			return
		}
		log.Printf("AdminDiamondAdjust error: %v", err)
		utils.InternalError(c, "调整失败")
		return
	}

	utils.SuccessWithMessage(c, "钻石调整成功", nil)
}
