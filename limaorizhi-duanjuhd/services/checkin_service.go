package services

import (
	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/models"
	"log"
	"time"

	"gorm.io/gorm"
)

// ========== 签到 Service ==========

type CheckInService struct{}

// CheckInResultDTO 签到结果（返回给前端）
type CheckInResultDTO struct {
	SignDate   string `json:"sign_date"`
	Continuous int    `json:"continuous"`
	TotalDays  int64  `json:"total_days"`
	Diamonds   int    `json:"diamonds"` // 本次签到获得的钻石
}

// CheckIn 执行每日签到
// 逻辑：
//  1. 查询今日是否已签到（唯一索引 uk_checkin 保证幂等）
//  2. 查询昨天是否有签到记录 → 决定连续天数
//  3. 插入今日记录
//  4. 统计累计签到天数
func (s *CheckInService) CheckIn(userID int64) (*CheckInResultDTO, error) {
	now := time.Now()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	// 检查今日是否已签到
	var existing models.CheckIn
	result := database.DB.Where("user_id = ? AND sign_date = ?", userID, today).First(&existing)
	if result.RowsAffected > 0 {
		// 今日已签到，返回已有记录（钻石奖励为0，已签到不再重复发放）
		total := s.countTotal(userID)
		return &CheckInResultDTO{
			SignDate:   existing.SignDate,
			Continuous: existing.Continuous,
			TotalDays:  total,
			Diamonds:   0,
		}, nil
	}

	// 查询昨天是否签到，决定连续天数
	var yRecord models.CheckIn
	continuous := 1
	yResult := database.DB.Where("user_id = ? AND sign_date = ?", userID, yesterday).First(&yRecord)
	if yResult.RowsAffected > 0 {
		continuous = yRecord.Continuous + 1
	}

	// 插入签到记录 + 发放钻石奖励（同一事务，保证原子性）
	record := models.CheckIn{
		UserID:     userID,
		SignDate:   today,
		Continuous: continuous,
	}
	diamondReward := 0
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 插入今日签到记录（唯一索引兜底并发）
		if err := tx.Create(&record).Error; err != nil {
			if isDuplicateKeyErr(err) {
				// 并发场景：已被其他请求插入，重新查询
				tx.Where("user_id = ? AND sign_date = ?", userID, today).First(&record)
				// 本次未真正签到（已被其他请求抢先），不发放钻石
				return nil
			}
			return err
		}

		// 2. 首次签到发放钻石奖励（同一事务内执行）
		diamondReward = config.AppConf.DiamondCheckinReward
		if diamondReward > 0 {
			if err := tx.Model(&models.User{}).Where("id = ?", userID).
				UpdateColumn("diamonds", gorm.Expr("diamonds + ?", diamondReward)).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.DiamondTransaction{
				UserID: userID,
				Amount: diamondReward,
				Type:   "checkin",
				Remark: "每日签到奖励",
				RefID:  record.ID,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	total := s.countTotal(userID)
	return &CheckInResultDTO{
		SignDate:   record.SignDate,
		Continuous: record.Continuous,
		TotalDays:  total,
		Diamonds:   diamondReward,
	}, nil
}

// countTotal 统计用户累计签到天数
func (s *CheckInService) countTotal(userID int64) int64 {
	var total int64
	if err := database.DB.Model(&models.CheckIn{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		log.Printf("countTotal error for user %d: %v", userID, err)
	}
	return total
}

// CheckInStatusDTO 签到状态（返回给前端）
type CheckInStatusDTO struct {
	CheckedToday bool     `json:"checked_today"` // 今日是否已签到
	Continuous   int      `json:"continuous"`   // 当前连续签到天数（最近一次）
	TotalDays    int64    `json:"total_days"`    // 累计签到天数
	RecentDates  []string `json:"recent_dates"`  // 最近7天签到日期列表
	Diamonds     int      `json:"diamonds"`      // 用户当前钻石余额
}

// GetStatus 查询用户签到状态
// 返回：今日是否已签到、连续天数、累计天数、最近7天签到记录
func (s *CheckInService) GetStatus(userID int64) (*CheckInStatusDTO, error) {
	now := time.Now()
	today := now.Format("2006-01-02")

	status := &CheckInStatusDTO{
		RecentDates: []string{},
	}

	// 查询今日是否已签到
	var todayRecord models.CheckIn
	result := database.DB.Where("user_id = ? AND sign_date = ?", userID, today).First(&todayRecord)
	if result.RowsAffected > 0 {
		status.CheckedToday = true
		status.Continuous = todayRecord.Continuous
	} else {
		// 今日未签到，查询最近一条记录获取连续天数
		var latest models.CheckIn
		latestResult := database.DB.Where("user_id = ?", userID).
			Order("sign_date DESC").First(&latest)
		if latestResult.RowsAffected > 0 {
			// 如果最近签到是昨天，则连续天数有效；否则重置为0（中断了）
			yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
			if latest.SignDate == yesterday {
				status.Continuous = latest.Continuous
			}
		}
	}

	// 累计签到天数
	status.TotalDays = s.countTotal(userID)

	// 用户钻石余额
	var user models.User
	if err := database.DB.Select("diamonds").Where("id = ?", userID).First(&user).Error; err != nil {
		log.Printf("GetStatus diamonds query error for user %d: %v", userID, err)
	}
	status.Diamonds = user.Diamonds

	// 最近7天签到记录
	sevenDaysAgo := now.AddDate(0, 0, -6).Format("2006-01-02")
	var recent []models.CheckIn
	if err := database.DB.Select("sign_date").
		Where("user_id = ? AND sign_date >= ?", userID, sevenDaysAgo).
		Order("sign_date ASC").
		Find(&recent).Error; err != nil {
		log.Printf("GetStatus recent dates query error for user %d: %v", userID, err)
	}
	for _, r := range recent {
		status.RecentDates = append(status.RecentDates, r.SignDate)
	}

	return status, nil
}
