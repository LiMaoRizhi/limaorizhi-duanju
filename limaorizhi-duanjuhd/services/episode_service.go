package services

import (
	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"gorm.io/gorm"
)

// ========== 集数 Service ==========

type EpisodeService struct{}

func (s *EpisodeService) ListByDramaID(dramaID int64) ([]models.Episode, error) {
	var episodes []models.Episode
	err := database.DB.Where("drama_id = ?", dramaID).
		Order("episode_no ASC").
		Find(&episodes).Error
	return episodes, err
}

func (s *EpisodeService) Create(d dto.EpisodeCreateDTO) error {
	// 校验短剧存在，防止创建孤儿剧集记录
	var dramaCount int64
	if err := database.DB.Model(&models.Drama{}).Where("id = ?", d.DramaID).Count(&dramaCount).Error; err != nil {
		return err
	}
	if dramaCount == 0 {
		return NewBusinessError("短剧不存在")
	}

	episode := models.Episode{
		DramaID:   d.DramaID,
		EpisodeNo: d.EpisodeNo,
		Title:     d.Title,
		VideoURL:  d.VideoURL,
		Duration:  d.Duration,
		IsFree:    d.IsFree,
	}
	return database.DB.Create(&episode).Error
}

func (s *EpisodeService) Update(id int64, d dto.EpisodeUpdateDTO) error {
	updates := map[string]interface{}{}
	if d.EpisodeNo != nil {
		updates["episode_no"] = *d.EpisodeNo
	}
	if d.Title != nil {
		updates["title"] = *d.Title
	}
	if d.VideoURL != nil {
		updates["video_url"] = *d.VideoURL
	}
	if d.Duration != nil {
		updates["duration"] = *d.Duration
	}
	if d.IsFree != nil {
		updates["is_free"] = *d.IsFree
	}
	if len(updates) == 0 {
		return ErrNoFieldsToUpdate
	}
	result := database.DB.Model(&models.Episode{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *EpisodeService) Delete(id int64) error {
	result := database.DB.Delete(&models.Episode{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
