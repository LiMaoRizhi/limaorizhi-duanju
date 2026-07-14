package services

import (
	"fmt"
	"strconv"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ========== 钻石 Service ==========

type DiamondService struct{}

// DiamondBalanceResult 钻石余额及兑换比率
type DiamondBalanceResult struct {
	Diamonds        int `json:"diamonds"`           // 用户当前钻石余额
	VipPerDay       int `json:"vip_per_day"`         // 兑换1天VIP所需钻石
	DramaUnlockCost int `json:"drama_unlock_cost"`   // 兑换解锁短剧所需钻石
	CheckinReward   int `json:"checkin_reward"`      // 每次签到奖励钻石
}

// GetBalance 查询用户钻石余额及兑换比率
func (s *DiamondService) GetBalance(userID int64) (*DiamondBalanceResult, error) {
	var user models.User
	if err := database.DB.Select("diamonds").Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	return &DiamondBalanceResult{
		Diamonds:        user.Diamonds,
		VipPerDay:       config.AppConf.DiamondVipPerDay,
		DramaUnlockCost: config.AppConf.DiamondDramaUnlock,
		CheckinReward:   config.AppConf.DiamondCheckinReward,
	}, nil
}

// ExchangeVip 使用钻石兑换VIP会员
// days: 兑换天数，cost = days * DiamondVipPerDay
func (s *DiamondService) ExchangeVip(userID int64, days int) error {
	if days <= 0 {
		return NewBusinessError("兑换天数必须大于0")
	}
	if days > 365 {
		return NewBusinessError("单次最多兑换365天")
	}

	cost := days * config.AppConf.DiamondVipPerDay
	if cost <= 0 {
		return NewBusinessError("兑换配置异常，请联系管理员")
	}

	now := time.Now()

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// FOR UPDATE 锁定用户行，防止并发兑换
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).First(&user).Error; err != nil {
			return fmt.Errorf("用户不存在: %w", err)
		}

		// 检查钻石余额
		if user.Diamonds < cost {
			return NewBusinessError(fmt.Sprintf("钻石不足，需要%d颗，当前余额%d颗", cost, user.Diamonds))
		}

		// 扣除钻石
		if err := tx.Model(&user).UpdateColumn("diamonds", gorm.Expr("diamonds - ?", cost)).Error; err != nil {
			return err
		}

		// 计算VIP到期时间：当前VIP未过期则续期，过期则从现在开始
		base := now
		if user.VipExpireTime != nil && user.VipExpireTime.After(now) {
			base = *user.VipExpireTime
		}
		newExpire := base.AddDate(0, 0, days)
		if err := tx.Model(&user).Update("vip_expire_time", newExpire).Error; err != nil {
			return err
		}

		// 记录钻石变动
		if err := tx.Create(&models.DiamondTransaction{
			UserID: userID,
			Amount: -cost,
			Type:   "vip",
			Remark: fmt.Sprintf("兑换%d天VIP会员", days),
			RefID:  int64(days),
		}).Error; err != nil {
			return err
		}

		return nil
	})

	return err
}

// ExchangeDrama 使用钻石兑换解锁短剧（永久）
func (s *DiamondService) ExchangeDrama(userID, dramaID int64) error {
	cost := config.AppConf.DiamondDramaUnlock
	if cost <= 0 {
		return NewBusinessError("兑换配置异常，请联系管理员")
	}

	// 前置查询：短剧是否存在且为付费内容
	var drama models.Drama
	if err := database.DB.Where("id = ? AND status = 1", dramaID).First(&drama).Error; err != nil {
		return NewBusinessError("短剧不存在")
	}
	if drama.IsFree == 1 {
		return NewBusinessError("该短剧为免费内容，无需解锁")
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// FOR UPDATE 锁定用户行
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).First(&user).Error; err != nil {
			return fmt.Errorf("用户不存在: %w", err)
		}

		// VIP用户无需兑换
		if user.VipExpireTime != nil && user.VipExpireTime.After(time.Now()) {
			return NewBusinessError("您是VIP用户，无需单独解锁")
		}

		// 检查是否已解锁
		var existing int64
		tx.Model(&models.UserUnlock{}).
			Where("user_id = ? AND drama_id = ? AND unlock_type = 'drama'", userID, dramaID).
			Count(&existing)
		if existing > 0 {
			return NewBusinessError("您已解锁该短剧")
		}

		// 检查钻石余额
		if user.Diamonds < cost {
			return NewBusinessError(fmt.Sprintf("钻石不足，需要%d颗，当前余额%d颗", cost, user.Diamonds))
		}

		// 扣除钻石
		if err := tx.Model(&user).UpdateColumn("diamonds", gorm.Expr("diamonds - ?", cost)).Error; err != nil {
			return err
		}

		// 创建永久解锁记录
		unlock := models.UserUnlock{
			UserID:     userID,
			DramaID:    dramaID,
			UnlockType: "drama",
			OrderNo:    fmt.Sprintf("DIAMOND-%d-%d", userID, time.Now().Unix()),
		}
		if err := tx.Create(&unlock).Error; err != nil {
			// 唯一索引冲突说明并发场景下另一事务已解锁，回滚钻石扣除
			return err
		}

		// 记录钻石变动
		if err := tx.Create(&models.DiamondTransaction{
			UserID: userID,
			Amount: -cost,
			Type:   "drama",
			Remark: fmt.Sprintf("兑换解锁短剧: %s", drama.Title),
			RefID:  dramaID,
		}).Error; err != nil {
			return err
		}

		return nil
	})

	return err
}

// GetHistory 查询钻石变动记录
func (s *DiamondService) GetHistory(userID int64, page, size int) ([]models.DiamondTransaction, int64, error) {
	page, size = NormalizePagination(page, size)

	var total int64
	if err := database.DB.Model(&models.DiamondTransaction{}).
		Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []models.DiamondTransaction
	err := database.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&records).Error
	return records, total, err
}

// AdminAdjust 管理员手动调整用户钻石余额
// amount: 正数=增加，负数=扣除
// remark: 调整原因（必填，用于审计）
// 使用事务 + FOR UPDATE 锁定用户行，防止并发问题
func (s *DiamondService) AdminAdjust(userID int64, amount int, remark string) error {
	if amount == 0 {
		return NewBusinessError("调整数量不能为0")
	}
	if remark == "" {
		return NewBusinessError("调整原因不能为空")
	}

	return database.DB.Transaction(func(tx *gorm.DB) error {
		// FOR UPDATE 锁定用户行
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", userID).First(&user).Error; err != nil {
			return NewBusinessError("用户不存在")
		}

		// 扣除时检查余额
		if amount < 0 && user.Diamonds+amount < 0 {
			return NewBusinessError("用户钻石余额不足，当前余额: " + strconv.Itoa(user.Diamonds) + "，尝试扣除: " + strconv.Itoa(-amount))
		}

		// 更新钻石余额
		if err := tx.Model(&user).UpdateColumn("diamonds", gorm.Expr("diamonds + ?", amount)).Error; err != nil {
			return err
		}

		// 记录钻石变动
		displayAmount := amount
		displayRemark := "管理员调整: " + remark
		if amount > 0 {
			displayRemark = "管理员增加钻石: " + remark
		} else if amount < 0 {
			displayRemark = "管理员扣除钻石: " + remark
		}
		if err := tx.Create(&models.DiamondTransaction{
			UserID: userID,
			Amount: displayAmount,
			Type:   "admin",
			Remark: displayRemark,
			RefID:  0,
		}).Error; err != nil {
			return err
		}

		return nil
	})
}

// AdminListTransactions 管理后台查询全局钻石变动记录（可按用户/类型筛选）
func (s *DiamondService) AdminListTransactions(page, size int, txType string, userID *int64) ([]models.DiamondTransaction, int64, error) {
	page, size = NormalizePagination(page, size)

	tx := database.DB.Model(&models.DiamondTransaction{})
	if txType != "" {
		tx = tx.Where("type = ?", txType)
	}
	if userID != nil && *userID > 0 {
		tx = tx.Where("user_id = ?", *userID)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []models.DiamondTransaction
	err := tx.Preload("User").
		Order("created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&records).Error
	return records, total, err
}
