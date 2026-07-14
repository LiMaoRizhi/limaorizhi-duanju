package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"gorm.io/gorm"
)

// ========== 短剧 Service ==========

type DramaService struct{}

func (s *DramaService) List(q dto.DramaQueryDTO) ([]models.Drama, int64, error) {
	var dramas []models.Drama
	var total int64

	page, size := NormalizePagination(q.Page, q.Size)

	tx := database.DB.Model(&models.Drama{})
	if q.Title != "" {
		// 转义 LIKE 通配符，防止用户输入 % 或 _ 改变匹配语义
		escaped := strings.ReplaceAll(q.Title, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "%", "\\%")
		escaped = strings.ReplaceAll(escaped, "_", "\\_")
		tx = tx.Where("title LIKE ? ESCAPE '\\'", "%"+escaped+"%")
	}
	if q.CategoryID > 0 {
		tx = tx.Where("category_id = ?", q.CategoryID)
	}
	if q.Status != nil {
		tx = tx.Where("status = ?", *q.Status)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	err := tx.Preload("Category").
		Order("created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&dramas).Error

	return dramas, total, err
}

func (s *DramaService) GetByID(id int64) (*models.Drama, error) {
	var drama models.Drama
	err := database.DB.Preload("Category").Preload("Episodes", func(db *gorm.DB) *gorm.DB {
		return db.Order("episode_no ASC")
	}).First(&drama, id).Error
	if err != nil {
		return nil, err
	}
	return &drama, nil
}

func (s *DramaService) Create(d dto.DramaCreateDTO) error {
	// 封面为空时使用默认占位图（Create 时尚无视频可截帧）
	coverURL := d.CoverURL
	if coverURL == "" {
		coverURL = DefaultCoverURL
	}
	drama := models.Drama{
		Title:         d.Title,
		CoverURL:      coverURL,
		Description:   d.Description,
		CategoryID:    d.CategoryID,
		Tags:          d.Tags,
		TotalEpisodes: d.TotalEpisodes,
		Status:        d.Status,
		IsFree:        d.IsFree,
		Price:         d.Price,
	}
	return database.DB.Create(&drama).Error
}

func (s *DramaService) Update(id int64, d dto.DramaUpdateDTO) error {
	updates := map[string]interface{}{}
	if d.Title != nil {
		updates["title"] = *d.Title
	}
	if d.CoverURL != nil {
		updates["cover_url"] = *d.CoverURL
	}
	if d.Description != nil {
		updates["description"] = *d.Description
	}
	if d.CategoryID != nil {
		updates["category_id"] = *d.CategoryID
	}
	if d.Tags != nil {
		updates["tags"] = *d.Tags
	}
	if d.TotalEpisodes != nil {
		updates["total_episodes"] = *d.TotalEpisodes
	}
	if d.Status != nil {
		updates["status"] = *d.Status
	}
	if d.IsFree != nil {
		updates["is_free"] = *d.IsFree
	}
	if d.Price != nil {
		updates["price"] = *d.Price
	}

	if len(updates) == 0 {
		return ErrNoFieldsToUpdate
	}
	result := database.DB.Model(&models.Drama{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete 删除短剧并级联清理关联数据（集数、点赞、收藏、播放历史），避免孤儿记录
func (s *DramaService) Delete(id int64) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("drama_id = ?", id).Delete(&models.Episode{}).Error; err != nil {
			return err
		}
		if err := tx.Where("drama_id = ?", id).Delete(&models.UserLike{}).Error; err != nil {
			return err
		}
		if err := tx.Where("drama_id = ?", id).Delete(&models.UserCollect{}).Error; err != nil {
			return err
		}
		if err := tx.Where("drama_id = ?", id).Delete(&models.PlayHistory{}).Error; err != nil {
			return err
		}
		// 清理解锁记录，避免孤儿数据
		if err := tx.Where("drama_id = ?", id).Delete(&models.UserUnlock{}).Error; err != nil {
			return err
		}
		result := tx.Delete(&models.Drama{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (s *DramaService) UpdateStatus(id int64, status int8) error {
	result := database.DB.Model(&models.Drama{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// 推荐列表（已发布的，按播放量排序）
func (s *DramaService) Recommend(page, size int) ([]models.Drama, int64, error) {
	var dramas []models.Drama
	var total int64
	page, size = NormalizePagination(page, size)

	tx := database.DB.Model(&models.Drama{}).Where("status = 1")
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询推荐总数失败: %w", err)
	}
	err := tx.Preload("Category").
		Order("play_count DESC, created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&dramas).Error
	return dramas, total, err
}

// Following 关注列表：返回最近 7 天内更新的已发布短剧
// Drama 表无 AuthorID 字段（短剧由管理员创建，非用户生成内容），
// 「关注」页作为「最新更新」流使用，展示近期发布或有新集数的短剧。
func (s *DramaService) Following(userID int64, page, size int) ([]models.Drama, int64, error) {
	page, size = NormalizePagination(page, size)

	if userID == 0 {
		return []models.Drama{}, 0, nil
	}

	// 返回最近 7 天内更新的已发布短剧
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	tx := database.DB.Model(&models.Drama{}).Where("status = 1 AND updated_at >= ?", sevenDaysAgo)

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询关注更新总数失败: %w", err)
	}

	var dramas []models.Drama
	err := tx.Preload("Category").
		Order("updated_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&dramas).Error
	return dramas, total, err
}

// ListPaid 付费短剧列表（已发布且 is_free=0）
func (s *DramaService) ListPaid(page, size int) ([]models.Drama, int64, error) {
	var dramas []models.Drama
	var total int64
	page, size = NormalizePagination(page, size)

	tx := database.DB.Model(&models.Drama{}).Where("status = 1 AND is_free = 0")
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询付费短剧总数失败: %w", err)
	}
	err := tx.Preload("Category").
		Order("play_count DESC, created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&dramas).Error
	return dramas, total, err
}

// IncrPlayCount 增加播放计数（同一已登录用户 24 小时内只计一次，防止刷量）
func (s *DramaService) IncrPlayCount(dramaID, userID int64) error {
	// 已登录用户：24 小时内去重，防止刷量
	if userID > 0 && database.RDB != nil {
		key := fmt.Sprintf("play:dedup:%d:%d", userID, dramaID)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		set, err := database.RDB.SetNX(ctx, key, 1, 24*time.Hour).Result()
		if err != nil {
			// Redis 不可用时放行，不阻塞播放，但记录日志便于排查
			log.Printf("WARNING: Redis SetNX failed for play dedup (drama=%d user=%d), allowing count: %v", dramaID, userID, err)
		} else if !set {
			// 24 小时内已记录过，不再重复计数
			return nil
		}
	}
	return database.DB.Model(&models.Drama{}).Where("id = ?", dramaID).
		UpdateColumn("play_count", gorm.Expr("play_count + 1")).Error
}

// Publish 批量发布短剧(创建短剧+集数,状态直接设为已发布)
func (s *DramaService) Publish(d dto.DramaPublishDTO) (*models.Drama, error) {
	// 封面为空时，尝试从第一集视频截取一帧作为封面
	// 截帧失败则回退到默认占位图
	coverURL := d.CoverURL
	if coverURL == "" && len(d.Episodes) > 0 {
		if extracted, err := ExtractCoverFromVideo(d.Episodes[0].VideoURL); err == nil {
			coverURL = extracted
		} else {
			log.Printf("Failed to extract cover from video, using default: %v", err)
			coverURL = DefaultCoverURL
		}
	}
	if coverURL == "" {
		coverURL = DefaultCoverURL
	}

	var drama models.Drama
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		drama = models.Drama{
			Title:         d.Title,
			CoverURL:      coverURL,
			Description:   d.Description,
			CategoryID:    d.CategoryID,
			Tags:          d.Tags,
			TotalEpisodes: d.TotalEpisodes,
			Status:        1, // 已发布
			IsFree:        d.IsFree,
			Price:         d.Price,
		}
		if err := tx.Create(&drama).Error; err != nil {
			return err
		}

		for _, ep := range d.Episodes {
			episode := models.Episode{
				DramaID:   drama.ID,
				EpisodeNo: ep.EpisodeNo,
				Title:     ep.Title,
				VideoURL:  ep.VideoURL,
				Duration:  ep.Duration,
				IsFree:    ep.IsFree,
			}
			if err := tx.Create(&episode).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &drama, nil
}
