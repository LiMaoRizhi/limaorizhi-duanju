package controllers

import (
	"io"
	"log"
	"strconv"

	"duanjuhouduan/dto"
	"duanjuhouduan/middleware"
	"duanjuhouduan/services"
	"duanjuhouduan/utils"

	"github.com/gin-gonic/gin"
)

var orderService = &services.OrderService{}
var vipPlanService = &services.VIPPlanService{}
var diamondService = &services.DiamondService{}

// ========== 支付相关 ==========

// AppVIPPlanList VIP套餐列表（公开接口，无需登录）
// GET /api/vip/plans
func AppVIPPlanList(c *gin.Context) {
	plans, err := vipPlanService.List()
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}
	utils.Success(c, plans)
}

// AppCreateOrder 创建支付订单（需登录）
// POST /api/payment/order
func AppCreateOrder(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.CreateOrderDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	result, err := orderService.CreateOrder(user.UserID, d)
	if err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("CreateOrder error: %v", err)
			utils.InternalError(c, "创建订单失败")
		}
		return
	}

	utils.Success(c, result)
}

// AppQueryOrderStatus 查询订单状态（需登录）
// GET /api/payment/order/:order_no
func AppQueryOrderStatus(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	orderNo := c.Param("order_no")
	if orderNo == "" {
		utils.BadRequest(c, "订单号不能为空")
		return
	}

	result, err := orderService.QueryOrderStatus(orderNo, user.UserID)
	if err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			utils.InternalError(c, "查询失败")
		}
		return
	}

	utils.Success(c, result)
}

// AlipayNotify 支付宝异步通知回调（公开接口，支付宝服务器调用）
// POST /api/payment/notify
func AlipayNotify(c *gin.Context) {
	if err := c.Request.ParseForm(); err != nil {
		c.String(200, "fail")
		return
	}

	values := c.Request.PostForm
	if len(values) == 0 {
		// 有些情况下可能用 Query 参数
		values = c.Request.Form
	}

	if err := orderService.HandleNotify(values); err != nil {
		log.Printf("AlipayNotify error: %v", err)
		c.String(200, "fail")
		return
	}

	// 必须返回 "success" 字符串，否则支付宝会重试
	c.String(200, "success")
}

// WxPayNotify 微信支付异步通知回调（公开接口，微信支付服务器调用）
// POST /api/payment/wechat-notify
func WxPayNotify(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		log.Printf("WxPayNotify: read body error: %v", err)
		c.JSON(200, gin.H{"code": "FAIL", "message": "读取请求体失败"})
		return
	}

	// 提取微信支付签名相关头，用于回调验签
	notifyHeaders := services.WxPayNotifyHeaders{
		Timestamp: c.GetHeader("Wechatpay-Timestamp"),
		Nonce:     c.GetHeader("Wechatpay-Nonce"),
		Signature: c.GetHeader("Wechatpay-Signature"),
		Serial:    c.GetHeader("Wechatpay-Serial"),
	}

	if err := orderService.HandleWxNotify(body, notifyHeaders); err != nil {
		log.Printf("WxPayNotify error: %v", err)
		c.JSON(200, gin.H{"code": "FAIL", "message": "处理失败"})
		return
	}

	// 微信支付要求返回 JSON 格式的成功响应
	c.JSON(200, gin.H{"code": "SUCCESS", "message": "成功"})
}

// ========== 钻石兑换相关 ==========

// AppDiamondBalance 查询钻石余额及兑换比率
// GET /api/user/diamond/balance
func AppDiamondBalance(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	result, err := diamondService.GetBalance(user.UserID)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.Success(c, result)
}

// AppExchangeVip 钻石兑换VIP会员
// POST /api/diamond/exchange-vip
func AppExchangeVip(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.DiamondExchangeVipDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := diamondService.ExchangeVip(user.UserID, d.Days); err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("ExchangeVip error: %v", err)
			utils.InternalError(c, "兑换失败")
		}
		return
	}

	// 返回最新的用户信息（含钻石余额和VIP状态）
	info, err := userService.GetByID(user.UserID)
	if err != nil {
		utils.SuccessWithMessage(c, "兑换成功", nil)
		return
	}
	utils.SuccessWithMessage(c, "兑换成功", userService.ToUserInfoDTO(info))
}

// AppExchangeDrama 钻石兑换解锁短剧
// POST /api/diamond/exchange-drama
func AppExchangeDrama(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	var d dto.DiamondExchangeDramaDTO
	if err := c.ShouldBindJSON(&d); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	if err := diamondService.ExchangeDrama(user.UserID, d.DramaID); err != nil {
		if isUserFacingError(err) {
			utils.BadRequest(c, err.Error())
		} else {
			log.Printf("ExchangeDrama error: %v", err)
			utils.InternalError(c, "兑换失败")
		}
		return
	}

	// 返回最新的用户信息
	info, err := userService.GetByID(user.UserID)
	if err != nil {
		utils.SuccessWithMessage(c, "解锁成功", nil)
		return
	}
	utils.SuccessWithMessage(c, "解锁成功", userService.ToUserInfoDTO(info))
}

// AppDiamondHistory 钻石变动记录
// GET /api/user/diamond/history
func AppDiamondHistory(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	page, size := parsePageParams(c)
	records, total, err := diamondService.GetHistory(user.UserID, page, size)
	if err != nil {
		utils.InternalError(c, "查询失败")
		return
	}

	utils.SuccessWithPage(c, records, total, page, size)
}

// AppCheckUnlock 检查用户是否已解锁某短剧（需登录）
// GET /api/user/unlock?drama_id=xxx
func AppCheckUnlock(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		utils.Unauthorized(c, "请先登录")
		return
	}

	dramaID, err := strconv.ParseInt(c.Query("drama_id"), 10, 64)
	if err != nil || dramaID == 0 {
		utils.BadRequest(c, "无效的短剧ID")
		return
	}

	unlocked := services.IsDramaUnlocked(user.UserID, dramaID)
	utils.Success(c, gin.H{
		"unlocked": unlocked,
		"is_vip":    services.IsUserVip(user.UserID),
	})
}
