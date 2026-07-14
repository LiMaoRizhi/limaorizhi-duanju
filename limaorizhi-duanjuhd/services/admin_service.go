package services

import (
	"fmt"
	"strings"

	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ========== 管理员 Service ==========

type AdminService struct{}

func (s *AdminService) Login(d dto.LoginDTO) (*dto.LoginResult, error) {
	var admin models.Admin
	err := database.DB.Where("username = ?", d.Username).First(&admin).Error
	if err != nil {
		return nil, NewBusinessError("用户名或密码错误")
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(d.Password))
	if err != nil {
		return nil, NewBusinessError("用户名或密码错误")
	}

	return &dto.LoginResult{
		Token:           "",
		Username:        admin.Username,
		Role:            admin.Role,
		UserID:          admin.ID,           // 供 controller 写入 JWT
		PasswordVersion: admin.PasswordVersion, // 供 controller 写入 JWT
	}, nil
}

func (s *AdminService) List(page, size int, keyword string) ([]models.User, int64, error) {
	var users []models.User
	var total int64
	page, size = NormalizePagination(page, size)

	tx := database.DB.Model(&models.User{})
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		tx = tx.Where("username LIKE ? OR email LIKE ? OR nickname LIKE ?", like, like, like)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询用户总数失败: %w", err)
	}
	err := tx.Order("created_at DESC").
		Offset((page - 1) * size).
		Limit(size).
		Find(&users).Error
	return users, total, err
}

func (s *AdminService) Create(d dto.AdminUserCreateDTO) error {
	_, err := registerUser(d.Email, d.Password, d.Nickname, d.Phone, d.Gender, d.Status, true)
	return err
}

func (s *AdminService) Update(id int64, d dto.AdminUserUpdateDTO) error {
	updates := map[string]interface{}{}
	if d.Nickname != nil {
		updates["nickname"] = *d.Nickname
	}
	if d.Avatar != nil {
		updates["avatar"] = *d.Avatar
	}
	if d.Phone != nil {
		phone := strings.TrimSpace(*d.Phone)
		if phone == "" {
			updates["phone"] = nil
		} else {
			updates["phone"] = phone
		}
	}
	if d.Gender != nil {
		updates["gender"] = *d.Gender
	}
	if d.Status != nil {
		updates["status"] = *d.Status
	}
	if d.Password != nil && *d.Password != "" {
		if err := ValidatePasswordComplexity(*d.Password); err != nil {
			return err
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(*d.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		updates["password"] = string(hashed)
	}

	if len(updates) == 0 {
		return ErrNoFieldsToUpdate
	}

	result := database.DB.Model(&models.User{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (s *AdminService) Delete(id int64) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Delete(&models.User{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		// 删除关联数据（user_id 作为关注者或被关注者）
		if err := tx.Where("user_id = ?", id).Delete(&models.UserLike{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.UserCollect{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.PlayHistory{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? OR follow_user_id = ?", id, id).Delete(&models.UserFollow{}).Error; err != nil {
			return err
		}
		// 清理解锁记录、订单、申诉，避免孤儿数据
		if err := tx.Where("user_id = ?", id).Delete(&models.UserUnlock{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.Order{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.Appeal{}).Error; err != nil {
			return err
		}
		return nil
	})
}
