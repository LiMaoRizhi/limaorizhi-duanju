package services

import (
	"strconv"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/models"
)

// ========== 系统配置 Service ==========

type SystemConfigService struct{}

// 钻石相关配置键名
const (
	ConfigKeyDiamondCheckinReward = "diamond_checkin_reward"
	ConfigKeyDiamondVipPerDay    = "diamond_vip_per_day"
	ConfigKeyDiamondDramaUnlock  = "diamond_drama_unlock"
)

// configKeys 管理后台可修改的配置键及其默认值和说明
var configKeys = []struct {
	Key     string
	Default string
	Remark  string
}{
	{ConfigKeyDiamondCheckinReward, "10", "每次签到奖励钻石数"},
	{ConfigKeyDiamondVipPerDay, "100", "兑换1天VIP所需钻石数"},
	{ConfigKeyDiamondDramaUnlock, "50", "兑换解锁一个短剧所需钻石数"},
}

// GetAll 获取所有可管理的系统配置
func (s *SystemConfigService) GetAll() ([]models.SystemConfig, error) {
	// 先确保配置行存在
	s.ensureDefaults()

	var configs []models.SystemConfig
	err := database.DB.Order("key ASC").Find(&configs).Error
	return configs, err
}

// Update 更新单个配置项
func (s *SystemConfigService) Update(key, value string) error {
	// 校验 key 是否在允许范围内
	allowed := false
	for _, k := range configKeys {
		if k.Key == key {
			allowed = true
			break
		}
	}
	if !allowed {
		return NewBusinessError("不支持的配置项: " + key)
	}

	// 校验值：钻石配置必须为正整数
	val, err := strconv.Atoi(value)
	if err != nil || val < 0 {
		return NewBusinessError("配置值必须为非负整数")
	}

	result := database.DB.Model(&models.SystemConfig{}).
		Where("key = ?", key).
		Update("value", value)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return NewBusinessError("配置项不存在: " + key)
	}

	// 热更新到内存
	s.ReloadIntoAppConf()

	return nil
}

// ensureDefaults 确保配置表中有默认行（幂等）
func (s *SystemConfigService) ensureDefaults() {
	for _, k := range configKeys {
		var existing models.SystemConfig
		result := database.DB.Where("key = ?", k.Key).First(&existing)
		if result.RowsAffected == 0 {
			database.DB.Create(&models.SystemConfig{
				Key:    k.Key,
				Value:  k.Default,
				Remark: k.Remark,
			})
		}
	}
}

// ReloadIntoAppConf 从 DB 重新加载钻石配置到 config.AppConf
// 启动时和配置更新后调用，实现热更新
func (s *SystemConfigService) ReloadIntoAppConf() {
	s.ensureDefaults()

	var configs []models.SystemConfig
	if err := database.DB.Find(&configs).Error; err != nil {
		return
	}

	for _, c := range configs {
		val, err := strconv.Atoi(c.Value)
		if err != nil {
			continue
		}
		switch c.Key {
		case ConfigKeyDiamondCheckinReward:
			config.AppConf.DiamondCheckinReward = val
		case ConfigKeyDiamondVipPerDay:
			config.AppConf.DiamondVipPerDay = val
		case ConfigKeyDiamondDramaUnlock:
			config.AppConf.DiamondDramaUnlock = val
		}
	}
}
