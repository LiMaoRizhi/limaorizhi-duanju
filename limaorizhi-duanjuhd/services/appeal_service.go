package services

import (
	"errors"
	"fmt"

	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"gorm.io/gorm"
)

// ErrAppealNotFound 申诉不存在
var ErrAppealNotFound = errors.New("申诉不存在")

// AppealService 申诉服务
type AppealService struct{}

var appealService = &AppealService{}

// GetAppealService 获取申诉服务实例
func GetAppealService() *AppealService {
	return appealService
}

// Submit 提交申诉
func (s *AppealService) Submit(userID int64, d dto.AppealSubmitDTO) (*models.Appeal, error) {
	// 校验申诉类型
	validTypes := map[string]bool{"ban": true, "account": true, "other": true}
	if !validTypes[d.Type] {
		return nil, NewBusinessError("无效的申诉类型")
	}

	appeal := models.Appeal{
		UserID:  userID,
		Type:    d.Type,
		Content: d.Content,
		Contact: d.Contact,
		Status:  0, // 待处理
	}

	if err := database.DB.Create(&appeal).Error; err != nil {
		return nil, err
	}
	return &appeal, nil
}

// List 分页查询申诉列表（管理后台用）
func (s *AppealService) List(q dto.AppealQueryDTO) ([]models.Appeal, int64, error) {
	var appeals []models.Appeal
	var total int64
	page, size := NormalizePagination(q.Page, q.Size)

	tx := database.DB.Model(&models.Appeal{})
	if q.Status != nil {
		tx = tx.Where("status = ?", *q.Status)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询申诉总数失败: %w", err)
	}
	err := tx.Preload("User").
		Order("created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&appeals).Error

	return appeals, total, err
}

// UpdateStatus 管理员处理申诉
func (s *AppealService) UpdateStatus(id int64, status int8, reply string) error {
	// 校验 status 合法值：仅允许 1=已通过 2=已拒绝，不允许改回 0=待处理
	if status != 1 && status != 2 {
		return NewBusinessError("无效的申诉状态值，仅允许 1(通过) 或 2(拒绝)")
	}

	var appeal models.Appeal
	if err := database.DB.First(&appeal, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrAppealNotFound
		}
		return err
	}

	updates := map[string]interface{}{
		"status": status,
		"reply":  reply,
	}
	return database.DB.Model(&appeal).Updates(updates).Error
}
