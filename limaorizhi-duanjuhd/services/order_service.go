package services

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"log"
	"net/url"
	"time"

	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"github.com/shopspring/decimal"
)

// ========== 订单 Service ==========

type OrderService struct{}

// generateOrderNo 生成唯一订单号: DJ + 年月日时分秒 + 8位随机数
// 使用 crypto/rand 防止高并发下碰撞（math/rand 未种子时序列可预测）
func generateOrderNo() string {
	now := time.Now()
	var randBytes [4]byte
	if _, err := rand.Read(randBytes[:]); err != nil {
		// 回退到时间戳，极端情况不应发生
		return fmt.Sprintf("DJ%s%08d", now.Format("20060102150405"), now.UnixNano()%100000000)
	}
	randNum := binary.BigEndian.Uint32(randBytes[:]) % 100000000
	return fmt.Sprintf("DJ%s%08d", now.Format("20060102150405"), randNum)
}

// CreateOrder 创建订单并获取支付调起参数
// VIP: 查 VIPPlan 获取价格，订单创建后返回支付参数
// Drama: 查 Drama 获取价格，创建整剧解锁订单
// PayMethod: alipay(默认) 或 wechat
// 使用事务 + FOR UPDATE 锁定用户行，防止并发下重复创建订单（竞态条件）
func (s *OrderService) CreateOrder(userID int64, d dto.CreateOrderDTO) (*dto.CreateOrderResult, error) {
	var subjectName string
	var amount decimal.Decimal

	// 确定支付方式（默认 alipay 保持向后兼容）
	payMethod := d.PayMethod
	if payMethod == "" {
		payMethod = "alipay"
	}
	if payMethod != "alipay" && payMethod != "wechat" {
		return nil, NewBusinessError("无效的支付方式")
	}

	// 前置查询（不需要事务）
	switch d.SubjectType {
	case "vip":
		var plan models.VIPPlan
		if err := database.DB.Where("id = ? AND status = 1", d.SubjectID).First(&plan).Error; err != nil {
			return nil, NewBusinessError("套餐不存在或已下架")
		}
		subjectName = plan.Name
		amount = plan.Price
	case "drama":
		var drama models.Drama
		if err := database.DB.Where("id = ? AND status = 1", d.SubjectID).First(&drama).Error; err != nil {
			return nil, NewBusinessError("短剧不存在")
		}
		// 价格为 0 的短剧无需解锁（完全免费或未定价）
		if drama.Price.IsZero() {
			return nil, NewBusinessError("该短剧为免费内容，无需解锁")
		}
		subjectName = drama.Title
		amount = drama.Price
	default:
		return nil, NewBusinessError("无效的商品类型")
	}

	// 事务 + FOR UPDATE 锁定用户行，防止并发重复创建订单
	var orderNo string
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 锁定用户行，串行化同一用户的并发下单请求
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).First(&user).Error; err != nil {
			return fmt.Errorf("用户不存在: %w", err)
		}

		// 在事务内再次检查已解锁状态（drama 类型）
		if d.SubjectType == "drama" {
			// VIP 用户无需购买
			if user.VipExpireTime != nil && user.VipExpireTime.After(time.Now()) {
				return NewBusinessError("您是 VIP 用户，无需单独解锁")
			}
			// 已解锁则无需重复购买
			var existing int64
			tx.Model(&models.UserUnlock{}).
				Where("user_id = ? AND drama_id = ?", userID, d.SubjectID).Count(&existing)
			if existing > 0 {
				return NewBusinessError("您已解锁该短剧")
			}
		}

		// 检查是否已有待支付订单（防止重复下单，适用于 vip 和 drama 类型）
		var pendingOrder int64
		tx.Model(&models.Order{}).
			Where("user_id = ? AND subject_type = ? AND subject_id = ? AND status = 0",
				userID, d.SubjectType, d.SubjectID).Count(&pendingOrder)
		if pendingOrder > 0 {
			return NewBusinessError("您已有待支付订单，请先完成支付或取消")
		}

		orderNo = generateOrderNo()
		order := models.Order{
			OrderNo:     orderNo,
			UserID:      userID,
			SubjectType: d.SubjectType,
			SubjectID:   d.SubjectID,
			SubjectName: subjectName,
			Amount:      amount,
			PayMethod:   payMethod,
			Status:      0,
		}
		if err := tx.Create(&order).Error; err != nil {
			return fmt.Errorf("创建订单失败: %w", err)
		}
		return nil
	})
	if err != nil {
		if IsBusinessError(err) {
			return nil, err
		}
		return nil, fmt.Errorf("创建订单失败: %w", err)
	}

	// 根据支付方式调用对应的支付服务（在事务外，避免长事务持有外部调用时间）
	if payMethod == "wechat" {
		// 微信支付：需要用户的 openid
		var user models.User
		if err := database.DB.Select("id, openid").Where("id = ?", userID).First(&user).Error; err != nil {
			return nil, fmt.Errorf("查询用户失败: %w", err)
		}
		if user.OpenID == nil || *user.OpenID == "" {
			return nil, NewBusinessError("未获取到微信 openid，请重新登录")
		}

		wxParams, err := WxPayCreateOrder(orderNo, subjectName, amount.String(), *user.OpenID)
		if err != nil {
			// 微信支付创建失败，关闭订单
			database.DB.Model(&models.Order{}).Where("order_no = ?", orderNo).Update("status", 2)
			if IsBusinessError(err) {
				return nil, err
			}
			return nil, fmt.Errorf("创建微信支付订单失败: %w", err)
		}

		return &dto.CreateOrderResult{
			OrderNo:     orderNo,
			Amount:      amount.String(),
			PayMethod:   "wechat",
			WxPayParams: wxParams,
		}, nil
	}

	// 默认：支付宝
	payString, err := AlipayTradeCreate(orderNo, subjectName, amount.String())
	if err != nil {
		// 支付宝创建失败，关闭订单
		database.DB.Model(&models.Order{}).Where("order_no = ?", orderNo).Update("status", 2)
		// 业务错误（如"支付功能暂未开放"）直接返回给用户，不包装为系统错误
		if IsBusinessError(err) {
			return nil, err
		}
		return nil, fmt.Errorf("创建支付交易失败: %w", err)
	}

	return &dto.CreateOrderResult{
		OrderNo:   orderNo,
		Amount:    amount.String(),
		PayMethod: "alipay",
		PayString: payString,
	}, nil
}

// HandleNotify 处理支付宝异步通知（由支付宝服务器回调）
// 验签后委托 processPaymentSuccess 执行订单状态更新和 VIP/解锁逻辑
// 幂等: 已支付的订单不会重复处理
func (s *OrderService) HandleNotify(values url.Values) error {
	// 验签：支付宝异步通知必须验签，防止伪造回调
	if err := AlipayVerifyNotify(values); err != nil {
		return fmt.Errorf("验签失败: %w", err)
	}

	orderNo := values.Get("out_trade_no")
	tradeStatus := values.Get("trade_status")
	alipayTradeNo := values.Get("trade_no")

	success := tradeStatus == "TRADE_SUCCESS" || tradeStatus == "TRADE_FINISHED"
	return s.processPaymentSuccess(orderNo, success, alipayTradeNo)
}

// HandleWxNotify 处理微信支付异步通知（由微信支付服务器回调）
// 验签并解密后委托 processPaymentSuccess 执行订单状态更新和 VIP/解锁逻辑
// 幂等: 已支付的订单不会重复处理
func (s *OrderService) HandleWxNotify(body []byte, headers WxPayNotifyHeaders) error {
	result, err := WxPayVerifyNotify(body, headers)
	if err != nil {
		return fmt.Errorf("微信支付回调验签失败: %w", err)
	}

	success := result.TradeState == "SUCCESS"
	return s.processPaymentSuccess(result.OutTradeNo, success, result.TransactionID)
}

// processPaymentSuccess 处理支付成功后的订单状态更新和业务逻辑（VIP续期/短剧解锁）
// 幂等: 已支付的订单不会重复处理
// 此方法不做验签，调用方需自行确保支付状态的可靠性：
//   - HandleNotify: 通过 AlipayVerifyNotify 验签确保来源可信
//   - HandleWxNotify: 通过 WxPayVerifyNotify 解密确保来源可信
//   - trySyncFromAlipay / trySyncFromWxPay: 通过服务端主动查询，结果可信
//
// 参数:
//   - orderNo: 订单号
//   - success: 是否支付成功
//   - tradeNo: 第三方交易号（支付宝 trade_no 或微信 transaction_id）
//
// 安全措施: 订单查询、幂等检查、状态更新全部在同一个事务内完成，
// 并对订单行加 FOR UPDATE 锁，消除 TOCTOU 竞态条件。
// 即使 HandleNotify 和 trySyncFromAlipay 并发到达，也不会重复处理。
func (s *OrderService) processPaymentSuccess(orderNo string, success bool, tradeNo string) error {
	// 只处理交易成功的通知（事务外快速过滤，减少无效事务）
	if !success {
		return nil
	}

	now := time.Now()

	// 事务: 查询订单(加锁) + 幂等检查 + 更新订单 + 执行 VIP 续期或短剧解锁
	// 整体在事务内完成，消除 TOCTOU 竞态条件
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// FOR UPDATE 锁定订单行，串行化并发支付回调
		var order models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_no = ?", orderNo).First(&order).Error; err != nil {
			return fmt.Errorf("订单不存在: %s", orderNo)
		}

		// 幂等: 已支付的订单不重复处理（事务内检查，防止并发穿透）
		if order.Status == 1 {
			return nil
		}

		// 更新订单状态（alipay_trade_no 字段复用于存储微信 transaction_id）
		if err := tx.Model(&order).Updates(map[string]interface{}{
			"status":          1,
			"alipay_trade_no": tradeNo,
			"paid_at":         now,
		}).Error; err != nil {
			return err
		}

		switch order.SubjectType {
		case "vip":
			// VIP 续期: 查套餐，计算到期时间
			var plan models.VIPPlan
			if err := tx.Where("id = ?", order.SubjectID).First(&plan).Error; err != nil {
				return err
			}
			// 基础时间: 当前 VIP 未过期则续期，过期则从现在开始
			var user models.User
			if err := tx.Where("id = ?", order.UserID).First(&user).Error; err != nil {
				return err
			}
			base := now
			if user.VipExpireTime != nil && user.VipExpireTime.After(now) {
				base = *user.VipExpireTime
			}
			// 根据套餐类型计算到期时间
			var newExpire time.Time
			switch plan.DurationType {
			case "day":
				newExpire = base.AddDate(0, 0, plan.Duration)
			case "month":
				newExpire = base.AddDate(0, plan.Duration, 0)
			case "year":
				newExpire = base.AddDate(plan.Duration, 0, 0)
			default:
				newExpire = base.AddDate(0, 0, plan.Duration)
			}
			if err := tx.Model(&user).Update("vip_expire_time", newExpire).Error; err != nil {
				return err
			}

		case "drama":
			// 整剧解锁: 创建永久解锁记录
			unlock := models.UserUnlock{
				UserID:     order.UserID,
				DramaID:    order.SubjectID,
				UnlockType: "drama",
				OrderNo:    order.OrderNo,
			}
			// 忽略唯一索引冲突（防止重复解锁）
			if err := tx.Create(&unlock).Error; err != nil {
				if !isDuplicateKeyErr(err) {
					return err
				}
			}
		}
		return nil
	})

	return err
}

// orderTimeout 超时时间：超过此时长的待支付订单自动关闭
const orderTimeout = 30 * time.Minute

// closeExpiredOrder 关闭超时未支付的订单（懒清理，在查询时触发）
// 安全措施：UPDATE 带 WHERE status = 0 条件，防止并发场景下覆盖已支付订单状态
// 即使 processPaymentSuccess 同时将 status 改为 1，此 UPDATE 因 WHERE 不匹配而影响 0 行
func (s *OrderService) closeExpiredOrder(order *models.Order) {
	if order.Status == 0 && time.Since(order.CreatedAt) > orderTimeout {
		// 仅当 status 仍为 0(待支付) 时才关闭，防止覆盖并发支付回调写入的 status=1
		result := database.DB.Model(order).Where("status = 0").Update("status", 2)
		if result.Error == nil && result.RowsAffected > 0 {
			order.Status = 2
		}
	}
}

// QueryOrderStatus 查询订单状态（同时主动向支付宝查询以兜底）
func (s *OrderService) QueryOrderStatus(orderNo string, userID int64) (*dto.OrderStatusResult, error) {
	var order models.Order
	if err := database.DB.Where("order_no = ? AND user_id = ?", orderNo, userID).First(&order).Error; err != nil {
		return nil, NewBusinessError("订单不存在")
	}

	// 先主动查询支付平台以兜底（客户端支付成功后回调可能延迟）
	// 必须在 closeExpiredOrder 之前执行：如果用户已付款但回调未到，
	// 此查询会同步支付成功状态，避免订单被误关闭
	if order.Status == 0 {
		if order.PayMethod == "wechat" {
			s.trySyncFromWxPay(&order)
		} else {
			s.trySyncFromAlipay(&order)
		}
	}

	// 超时关闭：待支付订单超过 30 分钟自动关闭
	// 在 trySyncFromAlipay 之后执行，确保已付款订单不会被关闭
	if order.Status == 0 {
		s.closeExpiredOrder(&order)
	}

	return &dto.OrderStatusResult{
		OrderNo:     order.OrderNo,
		Status:      order.Status,
		SubjectType: order.SubjectType,
		SubjectID:   order.SubjectID,
	}, nil
}

// trySyncFromAlipay 主动查询支付宝交易状态并同步
// 服务端直接调用支付宝API查询，结果可信，无需验签
// 直接调用 processPaymentSuccess 而非 HandleNotify（后者会验签但手动构造的 values 无签名）
func (s *OrderService) trySyncFromAlipay(order *models.Order) {
	tradeStatus, alipayTradeNo, err := AlipayTradeQuery(order.OrderNo)
	if err != nil {
		return
	}

	if tradeStatus == "TRADE_SUCCESS" || tradeStatus == "TRADE_FINISHED" {
		// 支付宝API确认已支付，直接处理支付成功逻辑（无需验签，API调用本身可信）
		if err := s.processPaymentSuccess(order.OrderNo, true, alipayTradeNo); err != nil {
			log.Printf("trySyncFromAlipay: processPaymentSuccess failed for order %s: %v", order.OrderNo, err)
			return
		}
		// 刷新本地状态
		database.DB.Where("order_no = ?", order.OrderNo).First(order)
	}
}

// trySyncFromWxPay 主动查询微信支付交易状态并同步
// 服务端直接调用微信支付API查询，结果可信，无需验签
func (s *OrderService) trySyncFromWxPay(order *models.Order) {
	tradeState, transactionID, err := WxPayQueryOrder(order.OrderNo)
	if err != nil {
		return
	}

	if tradeState == "SUCCESS" {
		if err := s.processPaymentSuccess(order.OrderNo, true, transactionID); err != nil {
			log.Printf("trySyncFromWxPay: processPaymentSuccess failed for order %s: %v", order.OrderNo, err)
			return
		}
		// 刷新本地状态
		database.DB.Where("order_no = ?", order.OrderNo).First(order)
	}
}

// IsDramaUnlocked 检查用户是否已解锁某个短剧
// VIP 用户自动解锁所有付费短剧
func IsDramaUnlocked(userID, dramaID int64) bool {
	// VIP 用户自动解锁
	if IsUserVip(userID) {
		return true
	}
	// 永久解锁记录
	var count int64
	database.DB.Model(&models.UserUnlock{}).
		Where("user_id = ? AND drama_id = ? AND unlock_type = 'drama'", userID, dramaID).
		Count(&count)
	return count > 0
}

// IsUserVip 检查用户是否为 VIP
func IsUserVip(userID int64) bool {
	var user models.User
	if err := database.DB.Select("vip_expire_time").Where("id = ?", userID).First(&user).Error; err != nil {
		return false
	}
	return user.VipExpireTime != nil && user.VipExpireTime.After(time.Now())
}

// BatchDramaUnlocked 批量查询解锁状态
func BatchDramaUnlocked(userID int64, dramaIDs []int64) (map[int64]bool, error) {
	result := make(map[int64]bool, len(dramaIDs))
	if len(dramaIDs) == 0 {
		return result, nil
	}

	// VIP 用户全部解锁
	if IsUserVip(userID) {
		for _, id := range dramaIDs {
			result[id] = true
		}
		return result, nil
	}

	// 查询永久解锁记录
	var unlocks []models.UserUnlock
	err := database.DB.Where("user_id = ? AND drama_id IN ? AND unlock_type = 'drama'", userID, dramaIDs).
		Find(&unlocks).Error
	if err != nil {
		return nil, err
	}
	for _, u := range unlocks {
		result[u.DramaID] = true
	}
	return result, nil
}

// ========== VIP 套餐 Service ==========

type VIPPlanService struct{}

func (s *VIPPlanService) List() ([]models.VIPPlan, error) {
	var plans []models.VIPPlan
	err := database.DB.Where("status = 1").
		Order("sort_order ASC, price ASC").
		Find(&plans).Error
	return plans, err
}

func (s *VIPPlanService) ListAll() ([]models.VIPPlan, error) {
	var plans []models.VIPPlan
	err := database.DB.Order("sort_order ASC").Find(&plans).Error
	return plans, err
}

func (s *VIPPlanService) Create(d dto.VIPPlanDTO) error {
	plan := models.VIPPlan{
		Name:         d.Name,
		Description:  d.Description,
		Price:        d.Price,
		OriginalPrice: d.OriginalPrice,
		Duration:     d.Duration,
		DurationType: d.DurationType,
		SortOrder:    d.SortOrder,
		Status:       d.Status,
	}
	return database.DB.Create(&plan).Error
}

func (s *VIPPlanService) Update(id int64, d dto.VIPPlanUpdateDTO) error {
	updates := map[string]interface{}{}
	if d.Name != nil {
		updates["name"] = *d.Name
	}
	if d.Description != nil {
		updates["description"] = *d.Description
	}
	if d.Price != nil {
		updates["price"] = *d.Price
	}
	if d.OriginalPrice != nil {
		updates["original_price"] = *d.OriginalPrice
	}
	if d.Duration != nil {
		updates["duration"] = *d.Duration
	}
	if d.DurationType != nil {
		updates["duration_type"] = *d.DurationType
	}
	if d.SortOrder != nil {
		updates["sort_order"] = *d.SortOrder
	}
	if d.Status != nil {
		updates["status"] = *d.Status
	}
	if len(updates) == 0 {
		return ErrNoFieldsToUpdate
	}
	result := database.DB.Model(&models.VIPPlan{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *VIPPlanService) Delete(id int64) error {
	// 检查是否有待支付订单引用此套餐
	// 如果有，拒绝删除：用户付款后 processPaymentSuccess 需要查 plan 计算续期时长
	var pendingCount int64
	database.DB.Model(&models.Order{}).
		Where("subject_type = 'vip' AND subject_id = ? AND status = 0", id).Count(&pendingCount)
	if pendingCount > 0 {
		return NewBusinessError(fmt.Sprintf("该套餐有 %d 笔待支付订单，无法删除，请先下架", pendingCount))
	}

	result := database.DB.Delete(&models.VIPPlan{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// ========== 订单管理 Service（管理后台） ==========

// ListForAdmin 管理后台订单列表（支持状态/类型/订单号筛选）
func (s *OrderService) ListForAdmin(q dto.OrderQueryDTO) ([]models.Order, int64, error) {
	q.Page, q.Size = NormalizePagination(q.Page, q.Size)

	tx := database.DB.Model(&models.Order{})
	if q.Status != nil {
		tx = tx.Where("status = ?", *q.Status)
	}
	if q.SubjectType != nil && *q.SubjectType != "" {
		tx = tx.Where("subject_type = ?", *q.SubjectType)
	}
	if q.OrderNo != "" {
		tx = tx.Where("order_no LIKE ?", "%"+q.OrderNo+"%")
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var orders []models.Order
	err := tx.Preload("User").
		Order("created_at DESC").
		Offset((q.Page - 1) * q.Size).
		Limit(q.Size).
		Find(&orders).Error
	return orders, total, err
}
