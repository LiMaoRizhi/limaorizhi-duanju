package services

import (
	"errors"
	"fmt"

	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ========== 用户互动 Service ==========

type UserInteractionService struct{}

// ToggleLike 点赞/取消点赞，返回当前是否已点赞
// 使用事务包裹查询+写入，避免并发下重复创建或计数漂移
func (s *UserInteractionService) ToggleLike(userID, dramaID int64) (bool, error) {
	return toggleInteraction(&models.UserLike{}, "like_count", userID, dramaID)
}

// IsLiked 查询是否已点赞
func (s *UserInteractionService) IsLiked(userID, dramaID int64) bool {
	var count int64
	database.DB.Model(&models.UserLike{}).
		Where("user_id = ? AND drama_id = ?", userID, dramaID).Count(&count)
	return count > 0
}

// BatchLiked 批量查询点赞状态，返回 dramaID -> bool
func (s *UserInteractionService) BatchLiked(userID int64, dramaIDs []int64) (map[int64]bool, error) {
	result := make(map[int64]bool, len(dramaIDs))
	if len(dramaIDs) == 0 {
		return result, nil
	}
	var likes []models.UserLike
	err := database.DB.Where("user_id = ? AND drama_id IN ?", userID, dramaIDs).Find(&likes).Error
	if err != nil {
		return nil, err
	}
	for _, l := range likes {
		result[l.DramaID] = true
	}
	return result, nil
}

// ToggleCollect 收藏/取消收藏，返回当前是否已收藏
// 使用事务包裹查询+写入，避免并发下重复创建或计数漂移
func (s *UserInteractionService) ToggleCollect(userID, dramaID int64) (bool, error) {
	return toggleInteraction(&models.UserCollect{}, "collect_count", userID, dramaID)
}

// toggleInteraction 点赞/收藏的共用事务逻辑：
// 已存在则删除并减计数，不存在则创建并加计数。计数使用 GREATEST 防 -1。
// 事务内校验短剧存在，避免 TOCTOU 竞争导致外键约束失败。
func toggleInteraction(table interface{}, countColumn string, userID, dramaID int64) (bool, error) {
	var active bool
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 事务内校验短剧存在，消除 TOCTOU 竞争
		var dramaExists int64
		tx.Model(&models.Drama{}).Where("id = ?", dramaID).Count(&dramaExists)
		if dramaExists == 0 {
			return NewBusinessError("短剧不存在")
		}

		// 用原生查询删除已存在记录，避免泛型 First+Delete 两步
		result := tx.Where("user_id = ? AND drama_id = ?", userID, dramaID).
			Delete(table)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected > 0 {
			// 已删除 → 减计数
			if err := tx.Model(&models.Drama{}).Where("id = ?", dramaID).
				UpdateColumn(countColumn, gorm.Expr("GREATEST("+countColumn+" - 1, 0)")).Error; err != nil {
				return err
			}
			active = false
			return nil
		}
		// 不存在 → 创建并加计数
		switch t := table.(type) {
		case *models.UserLike:
			if err := tx.Create(&models.UserLike{UserID: userID, DramaID: dramaID}).Error; err != nil {
				return err
			}
		case *models.UserCollect:
			if err := tx.Create(&models.UserCollect{UserID: userID, DramaID: dramaID}).Error; err != nil {
				return err
			}
		default:
			_ = t
			return errors.New("unsupported interaction table")
		}
		if err := tx.Model(&models.Drama{}).Where("id = ?", dramaID).
			UpdateColumn(countColumn, gorm.Expr(countColumn+" + 1")).Error; err != nil {
			return err
		}
		active = true
		return nil
	})
	return active, err
}

// IsCollected 查询是否已收藏
func (s *UserInteractionService) IsCollected(userID, dramaID int64) bool {
	var count int64
	database.DB.Model(&models.UserCollect{}).
		Where("user_id = ? AND drama_id = ?", userID, dramaID).Count(&count)
	return count > 0
}

// BatchCollected 批量查询收藏状态，返回 dramaID -> bool
func (s *UserInteractionService) BatchCollected(userID int64, dramaIDs []int64) (map[int64]bool, error) {
	result := make(map[int64]bool, len(dramaIDs))
	if len(dramaIDs) == 0 {
		return result, nil
	}
	var collects []models.UserCollect
	err := database.DB.Where("user_id = ? AND drama_id IN ?", userID, dramaIDs).Find(&collects).Error
	if err != nil {
		return nil, err
	}
	for _, c := range collects {
		result[c.DramaID] = true
	}
	return result, nil
}

// ListCollects 用户收藏列表（含短剧详情）
func (s *UserInteractionService) ListCollects(userID int64, page, size int) ([]models.Drama, int64, error) {
	var dramas []models.Drama
	var total int64
	page, size = NormalizePagination(page, size)

	if err := database.DB.Model(&models.UserCollect{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询收藏总数失败: %w", err)
	}
	err := database.DB.Model(&models.Drama{}).
		Joins("JOIN user_collects ON user_collects.drama_id = dramas.id").
		Where("user_collects.user_id = ?", userID).
		Preload("Category").
		Order("user_collects.created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&dramas).Error
	// 收藏列表中的短剧必然已收藏
	for i := range dramas {
		dramas[i].IsCollected = true
	}
	return dramas, total, err
}

// ListLikes 用户点赞列表（含短剧详情）
func (s *UserInteractionService) ListLikes(userID int64, page, size int) ([]models.Drama, int64, error) {
	var dramas []models.Drama
	var total int64
	page, size = NormalizePagination(page, size)

	if err := database.DB.Model(&models.UserLike{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询点赞总数失败: %w", err)
	}
	err := database.DB.Model(&models.Drama{}).
		Joins("JOIN user_likes ON user_likes.drama_id = dramas.id").
		Where("user_likes.user_id = ?", userID).
		Preload("Category").
		Order("user_likes.created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&dramas).Error
	// 点赞列表中的短剧必然已点赞
	for i := range dramas {
		dramas[i].IsLiked = true
	}
	return dramas, total, err
}

// SaveHistory 保存/更新播放历史
// 使用 ON CONFLICT upsert（原子操作），消除 read-then-write 竞态条件。
// 同一用户同一短剧只保留一条记录（唯一索引 uk_history 保证）。
func (s *UserInteractionService) SaveHistory(userID int64, d dto.HistorySaveDTO) error {
	history := models.PlayHistory{
		UserID:       userID,
		DramaID:      d.DramaID,
		EpisodeID:    d.EpisodeID,
		PlayPosition: d.PlayPosition,
	}
	// ON CONFLICT (user_id, drama_id) DO UPDATE SET episode_id=, play_position=, updated_at=
	return database.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "drama_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"episode_id", "play_position", "updated_at"}),
	}).Create(&history).Error
}

// ListHistory 用户播放历史（含短剧详情）
func (s *UserInteractionService) ListHistory(userID int64, page, size int) ([]models.PlayHistory, int64, error) {
	var histories []models.PlayHistory
	var total int64
	page, size = NormalizePagination(page, size)

	if err := database.DB.Model(&models.PlayHistory{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询历史总数失败: %w", err)
	}
	err := database.DB.Where("user_id = ?", userID).
		Preload("Drama", func(db *gorm.DB) *gorm.DB {
			return db.Preload("Category")
		}).
		Order("updated_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&histories).Error
	return histories, total, err
}

// GetHistoryByDrama 获取用户对某短剧的播放历史（用于恢复播放进度）
func (s *UserInteractionService) GetHistoryByDrama(userID, dramaID int64) (*models.PlayHistory, error) {
	var history models.PlayHistory
	err := database.DB.Where("user_id = ? AND drama_id = ?", userID, dramaID).First(&history).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &history, nil
}

// FollowUser 关注/取关用户，返回当前是否已关注
// 使用事务包裹校验+删除+创建，避免 TOCTOU 竞争导致外键约束失败
func (s *UserInteractionService) FollowUser(userID, followUserID int64) (bool, error) {
	if userID == followUserID {
		return false, NewBusinessError("不能关注自己")
	}

	var active bool
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 事务内校验目标用户存在，消除 TOCTOU 竞争
		var exists int64
		tx.Model(&models.User{}).Where("id = ?", followUserID).Count(&exists)
		if exists == 0 {
			return NewBusinessError("目标用户不存在")
		}

		// 先尝试删除已存在的关注记录
		result := tx.Where("user_id = ? AND follow_user_id = ?", userID, followUserID).
			Delete(&models.UserFollow{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected > 0 {
			// 已删除 → 取消关注
			active = false
			return nil
		}
		// 不存在 → 创建关注记录
		if err := tx.Create(&models.UserFollow{
			UserID:       userID,
			FollowUserID: followUserID,
		}).Error; err != nil {
			return err
		}
		active = true
		return nil
	})
	return active, err
}
