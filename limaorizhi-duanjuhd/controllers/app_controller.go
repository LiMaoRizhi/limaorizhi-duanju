package controllers

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"duanjuhouduan/config"
	"duanjuhouduan/dto"
	"duanjuhouduan/middleware"
	"duanjuhouduan/models"
	"duanjuhouduan/services"
	"duanjuhouduan/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// isUserFacingError 判断是否为业务逻辑错误（可安全返回给用户），
// 而非数据库连接等系统错误（不应暴露内部细节）
// 使用 BusinessError 类型判断，替代脆弱的字符串匹配
func isUserFacingError(err error) bool {
	return errors.Is(err, services.ErrNoFieldsToUpdate) ||
		services.IsBusinessError(err)
}

// ========== APP 端：短剧 ==========

// fillInteractionFlags 为已登录用户批量填充短剧列表的 IsLiked/IsCollected 状态
func fillInteractionFlags(user *middleware.CurrentUser, dramas []models.Drama) {
	if user == nil || len(dramas) == 0 {
		return
	}
	dramaIDs := make([]int64, len(dramas))
	for i, d := range dramas {
		dramaIDs[i] = d.ID
	}
	if liked, err := interactionService.BatchLiked(user.UserID, dramaIDs); err == nil {
		for i := range dramas {
			dramas[i].IsLiked = liked[dramas[i].ID]
		}
	}
	if collected, err := interactionService.BatchCollected(user.UserID, dramaIDs); err == nil {
		for i := range dramas {
			dramas[i].IsCollected = collected[dramas[i].ID]
		}
	}
}

// AppDramaList 短剧列表（按分类筛选 + 标题搜索，只返回已发布）
func AppDramaList(c *gin.Context) {
	page, size := parsePageParams(c)
	categoryID, _ := strconv.ParseInt(c.Query("category_id"), 10, 64)
	title := strings.TrimSpace(c.Query("title"))

	publishedStatus := int8(1)
	q := dto.DramaQueryDTO{
		Page:       page,
		Size:       size,
		Title:      title,
		CategoryID: categoryID,
		Status:     &publishedStatus,
	}

	dramas, total, err := dramaService.List(q)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	fillInteractionFlags(middleware.GetUser(c), dramas)

	utils.SuccessWithPage(c, dramas, total, page, size)
}

// AppDramaRecommend 推荐短剧列表
func AppDramaRecommend(c *gin.Context) {
	page, size := parsePageParams(c)

	dramas, total, err := dramaService.Recommend(page, size)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	fillInteractionFlags(middleware.GetUser(c), dramas)

	utils.SuccessWithPage(c, dramas, total, page, size)
}

// AppDramaFollowing 关注短剧列表
func AppDramaFollowing(c *gin.Context) {
	page, size := parsePageParams(c)

	user := middleware.GetUser(c)
	var userID int64 = 0
	if user != nil {
		userID = user.UserID
	}

	dramas, total, err := dramaService.Following(userID, page, size)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	fillInteractionFlags(user, dramas)

	utils.SuccessWithPage(c, dramas, total, page, size)
}

// AppDramaDetail 短剧详情（仅返回已发布短剧，防未发布内容泄露）
func AppDramaDetail(c *gin.Context) {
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

	// 校验发布状态：未发布/已下架的短剧不对外暴露
	if drama.Status != 1 {
		utils.NotFound(c, "短剧不存在")
		return
	}

	// 已登录用户：附带点赞/收藏/解锁状态
	user := middleware.GetUser(c)
	if user != nil {
		drama.IsLiked = interactionService.IsLiked(user.UserID, id)
		drama.IsCollected = interactionService.IsCollected(user.UserID, id)
		drama.IsUnlocked = drama.IsFree == 1 || services.IsDramaUnlocked(user.UserID, id)
	}

	utils.Success(c, drama)
}

// AppDramaEpisodes 集数列表（仅返回已发布短剧的集数，防未发布内容泄漏）
// 已登录用户附带 is_unlocked 字段：VIP 用户全部解锁，非 VIP 用户标记已解锁的集数
func AppDramaEpisodes(c *gin.Context) {
	dramaID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	// 校验短剧存在且已发布
	drama, err := dramaService.GetByID(dramaID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "短剧不存在")
		} else {
			utils.InternalError(c, "查询失败")
		}
		return
	}
	if drama.Status != 1 {
		utils.NotFound(c, "短剧不存在")
		return
	}

	episodes, err := episodeService.ListByDramaID(dramaID)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	// 为用户填充解锁状态
	user := middleware.GetUser(c)
	if user != nil {
		isVip := services.IsUserVip(user.UserID)
		// 整剧解锁状态只需查一次（同一短剧所有非免费集共享同一解锁结果）
		// 避免对每集单独查询，消除 N+1 问题
		dramaUnlocked := false
		if !isVip {
			dramaUnlocked = services.IsDramaUnlocked(user.UserID, dramaID)
		}
		for i := range episodes {
			// VIP 用户全部解锁，免费集数永远解锁
			if isVip || episodes[i].IsFree == 1 {
				episodes[i].IsUnlocked = true
			} else {
				episodes[i].IsUnlocked = dramaUnlocked
			}
		}
	} else {
		// 未登录用户：免费集可看，付费集锁定
		for i := range episodes {
			episodes[i].IsUnlocked = episodes[i].IsFree == 1
		}
	}

	utils.Success(c, episodes)
}

// ========== APP 端：分类 ==========

func AppCategoryList(c *gin.Context) {
	categories, err := categoryService.List()
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	utils.Success(c, categories)
}

// ========== APP 端：用户认证 ==========

// AppSendCode 发送验证码
// POST /api/auth/send-code
func AppSendCode(c *gin.Context) {
	var d dto.SendCodeDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	if err := emailService.SendAndStoreCode(d.Email, d.Type); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.SuccessWithMessage(c, "验证码已发送", nil)
}

// AppUserRegister 邮箱注册（需验证码）
func AppUserRegister(c *gin.Context) {
	var d dto.UserRegisterDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 校验验证码
	ok, err := emailService.VerifyCode(d.Email, d.Code)
	if err != nil || !ok {
		msg := "验证码错误"
		if err != nil {
			msg = err.Error()
		}
		utils.BadRequest(c, msg)
		return
	}

	user, err := userService.Register(d)
	if err != nil {
		// 区分已知业务错误和未知系统错误，避免泄露内部细节
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("Register error: %v", err)
			utils.InternalError(c, "注册失败，请稍后重试")
		}
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Username, "user")
	if err != nil {
		utils.InternalError(c, "生成token失败")
		return
	}

	utils.Success(c, dto.EmailLoginResult{
		Token: token,
		User:  userService.ToUserInfoDTO(user),
	})
}

// AppResetPassword 重置密码（验证码 + 新密码）
// POST /api/auth/reset-password
func AppResetPassword(c *gin.Context) {
	var d dto.ResetPasswordDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 校验验证码
	ok, err := emailService.VerifyCode(d.Email, d.Code)
	if err != nil || !ok {
		msg := "验证码错误"
		if err != nil {
			msg = err.Error()
		}
		utils.BadRequest(c, msg)
		return
	}

	if err := userService.ResetPassword(d.Email, d.NewPassword); err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("ResetPassword error: %v", err)
			utils.InternalError(c, "重置失败，请稍后重试")
		}
		return
	}

	utils.SuccessWithMessage(c, "密码重置成功", nil)
}

// AppEmailLogin 邮箱登录（App 端主要入口）
// POST /api/auth/login
func AppEmailLogin(c *gin.Context) {
	var d dto.EmailLoginDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	user, err := userService.EmailLogin(d.Email, d.Password)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Username, "user")
	if err != nil {
		utils.InternalError(c, "生成token失败")
		return
	}

	utils.Success(c, dto.EmailLoginResult{
		Token: token,
		User:  userService.ToUserInfoDTO(user),
	})
}

// AppWxLogin 微信小程序登录（手机号一键登录）
// POST /api/auth/wx-login
// 前端传入 wx.login() 的 code 和 getPhoneNumber 的 phoneCode
// 后端获取 openid + 手机号，查/建用户，返回 token
func AppWxLogin(c *gin.Context) {
	var d dto.WxLoginDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	token, user, err := services.WxLoginComplete(d.Code, d.PhoneCode)
	if err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("WxLogin error: %v", err)
			utils.InternalError(c, "登录失败，请稍后重试")
		}
		return
	}

	utils.Success(c, dto.EmailLoginResult{
		Token: token,
		User:  userService.ToUserInfoDTO(user),
	})
}

// AppUserLogin 用户名登录（保留兼容，App 一般不用）
func AppUserLogin(c *gin.Context) {
	var d dto.LoginDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	user, err := userService.Login(d.Username, d.Password)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Username, "user")
	if err != nil {
		utils.InternalError(c, "生成token失败")
		return
	}

	utils.Success(c, dto.EmailLoginResult{
		Token: token,
		User:  userService.ToUserInfoDTO(user),
	})
}

// AppUserInfo 当前用户信息
func AppUserInfo(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	info, err := userService.GetByID(user.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "用户不存在")
		} else {
			utils.InternalError(c, "查询失败")
		}
		return
	}

	utils.Success(c, userService.ToUserInfoDTO(info))
}

// AppUpdateProfile 更新用户资料（昵称）
// PUT /api/user/profile
func AppUpdateProfile(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.UpdateProfileDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	updated, err := userService.UpdateProfile(user.UserID, d)
	if err != nil {
		if errors.Is(err, services.ErrNoFieldsToUpdate) {
			utils.BadRequest(c, "没有需要更新的字段")
			return
		}
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("UpdateProfile error: %v", err)
			utils.InternalError(c, "更新失败，请稍后重试")
		}
		return
	}

	utils.Success(c, userService.ToUserInfoDTO(updated))
}

// AppUploadAvatar 用户上传头像
// POST /api/user/avatar (multipart form: file=xxx.jpg)
func AppUploadAvatar(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	// saveUploadedFile 失败时已发送错误响应，无需额外处理
	// 返回 savePath 用于失败时清理物理文件
	savePath, url, _, ok := saveUploadedFile(c, "avatars", allowedImageExt, config.AppConf.MaxUploadSize, "image")
	if !ok {
		return
	}

	// 获取旧头像路径，用于更新成功后清理
	var oldAvatarPath string
	oldUser, _ := userService.GetByID(user.UserID)
	if oldUser != nil && oldUser.Avatar != "" {
		oldFilename := oldUser.Avatar
		if idx := strings.LastIndex(oldFilename, "/"); idx >= 0 {
			oldFilename = oldFilename[idx+1:]
		}
		if oldFilename != "" {
			oldAvatarPath = filepath.Join(config.AppConf.UploadDir, "avatars", oldFilename)
		}
	}

	updated, err := userService.UpdateAvatar(user.UserID, url)
	if err != nil {
		// DB 更新失败：删除已上传的物理文件，避免孤儿文件
		os.Remove(savePath)
		log.Printf("AppUploadAvatar DB update error: %v", err)
		utils.InternalError(c, "更新头像失败")
		return
	}

	// 清理旧头像文件（忽略错误，文件可能不存在或路径不合法）
	if oldAvatarPath != "" {
		os.Remove(oldAvatarPath)
	}

	utils.Success(c, userService.ToUserInfoDTO(updated))
}

// ========== APP 端：用户互动 ==========

// AppToggleLike 点赞/取消点赞
// POST /api/user/like
func AppToggleLike(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.DramaIDRequest
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	liked, err := interactionService.ToggleLike(user.UserID, d.DramaID)
	if err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			utils.InternalError(c, "操作失败")
		}
		return
	}

	utils.Success(c, gin.H{"liked": liked})
}

// AppToggleCollect 收藏/取消收藏
// POST /api/user/collect
func AppToggleCollect(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.DramaIDRequest
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	collected, err := interactionService.ToggleCollect(user.UserID, d.DramaID)
	if err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			utils.InternalError(c, "操作失败")
		}
		return
	}

	utils.Success(c, gin.H{"collected": collected})
}

// AppCollectList 我的收藏列表
// GET /api/user/collects
func AppCollectList(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	page, size := parsePageParams(c)
	dramas, total, err := interactionService.ListCollects(user.UserID, page, size)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, dramas, total, page, size)
}

// AppSaveHistory 保存播放历史
// POST /api/user/history
func AppSaveHistory(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.HistorySaveDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := interactionService.SaveHistory(user.UserID, d); err != nil {
		utils.InternalError(c, "保存失败")
		return
	}

	utils.Success(c, nil)
}

// AppHistoryList 播放历史列表
// GET /api/user/history
func AppHistoryList(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	page, size := parsePageParams(c)
	histories, total, err := interactionService.ListHistory(user.UserID, page, size)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, histories, total, page, size)
}

// AppHistoryByDrama 获取用户对某短剧的播放历史（用于恢复播放进度）
// GET /api/user/history/:dramaId
func AppHistoryByDrama(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	dramaID, err := strconv.ParseInt(c.Param("dramaId"), 10, 64)
	if err != nil || dramaID == 0 {
		utils.BadRequest(c, "无效的短剧ID")
		return
	}

	history, err := interactionService.GetHistoryByDrama(user.UserID, dramaID)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.Success(c, history)
}

// AppFollowUser 关注/取关用户
// POST /api/user/follow
func AppFollowUser(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.UserFollowDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	followed, err := interactionService.FollowUser(user.UserID, d.FollowUserID)
	if err != nil {
		// 区分业务错误和系统错误，避免泄露内部细节
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("FollowUser error: %v", err)
			utils.InternalError(c, "操作失败")
		}
		return
	}

	utils.Success(c, gin.H{"followed": followed})
}

// AppRecordPlay 记录播放（增加播放计数）
// POST /api/dramas/:id/play  （加 OptionalAuth + 限流，已登录用户写历史）
// 先解析 body 并校验，再执行 IncrPlayCount，避免“计数成功但历史失败”的部分成功问题
func AppRecordPlay(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "无效的ID")
		return
	}

	// 校验短剧存在且已发布，防刷未发布/已下架短剧的播放量
	drama, err := dramaService.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.NotFound(c, "短剧不存在")
		} else {
			utils.InternalError(c, "查询失败")
		}
		return
	}
	if drama.Status != 1 {
		utils.NotFound(c, "短剧不存在")
		return
	}

	// 先解析 body（可能为空，仅计数场景）
	user := middleware.GetUser(c)
	var userID int64 = 0
	if user != nil {
		userID = user.UserID
	}
	var historyDTO dto.HistorySaveDTO
	if user != nil {
		// 容错：body 可能为空（仅计数），忽略 EOF 错误
		if err := c.ShouldBindJSON(&historyDTO); err != nil && err != io.EOF {
			log.Printf("AppRecordPlay: failed to bind body for drama %d: %v", id, err)
		}
	}

	// 执行播放计数增加（已登录用户 24h 内去重）
	if err := dramaService.IncrPlayCount(id, userID); err != nil {
		utils.InternalError(c, "记录播放失败")
		return
	}

	// 已登录用户顺便写入播放历史（不阻塞主流程，但记录错误日志便于排查）
	if user != nil && historyDTO.EpisodeID > 0 {
		historyDTO.DramaID = id
		if err := interactionService.SaveHistory(user.UserID, historyDTO); err != nil {
			log.Printf("AppRecordPlay: failed to save history for user %d drama %d: %v", user.UserID, id, err)
		}
	}

	utils.Success(c, nil)
}

// ========== APP 端：用户申诉 ==========

// AppLikeList 我的点赞列表
// GET /api/user/likes
func AppLikeList(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	page, size := parsePageParams(c)
	dramas, total, err := interactionService.ListLikes(user.UserID, page, size)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, dramas, total, page, size)
}

// AppPaidDramaList 付费短剧列表
// GET /api/dramas/paid
func AppPaidDramaList(c *gin.Context) {
	page, size := parsePageParams(c)
	dramas, total, err := dramaService.ListPaid(page, size)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	user := middleware.GetUser(c)
	fillInteractionFlags(user, dramas)

	// 为已登录用户填充解锁状态
	if user != nil && len(dramas) > 0 {
		dramaIDs := make([]int64, len(dramas))
		for i, d := range dramas {
			dramaIDs[i] = d.ID
		}
		if unlocked, err := services.BatchDramaUnlocked(user.UserID, dramaIDs); err == nil {
			for i := range dramas {
				dramas[i].IsUnlocked = unlocked[dramas[i].ID]
			}
		}
	}

	utils.SuccessWithPage(c, dramas, total, page, size)
}

// AppSubmitAppeal 提交申诉（需登录）
// POST /api/user/appeal
func AppSubmitAppeal(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.AppealSubmitDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	appeal, err := appealService.Submit(user.UserID, d)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	utils.Success(c, appeal)
}

// ========== APP 端：打卡签到 ==========

// AppCheckInStatus 查询今日签到状态
// GET /api/user/check-in/status
func AppCheckInStatus(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	status, err := checkInService.GetStatus(user.UserID)
	if err != nil {
		log.Printf("CheckInStatus error: %v", err)
		utils.InternalError(c, "查询失败")
		return
	}

	utils.Success(c, status)
}

// AppCheckIn 用户每日打卡签到
// POST /api/user/check-in
func AppCheckIn(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	result, err := checkInService.CheckIn(user.UserID)
	if err != nil {
		log.Printf("CheckIn error: %v", err)
		utils.InternalError(c, "签到失败，请稍后重试")
		return
	}

	utils.Success(c, result)
}
