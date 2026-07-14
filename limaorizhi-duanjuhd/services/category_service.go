package services

import (
	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"gorm.io/gorm"
)

// ========== 分类 Service ==========

type CategoryService struct{}

func (s *CategoryService) List() ([]models.Category, error) {
	var categories []models.Category
	err := database.DB.Where("status = 1").
		Order("sort_order ASC").
		Find(&categories).Error
	return categories, err
}

func (s *CategoryService) ListAll() ([]models.Category, error) {
	var categories []models.Category
	err := database.DB.Order("sort_order ASC").Find(&categories).Error
	return categories, err
}

func (s *CategoryService) Create(d dto.CategoryDTO) error {
	cat := models.Category{
		Name:      d.Name,
		Icon:      d.Icon,
		SortOrder: d.SortOrder,
		Status:    d.Status,
	}
	return database.DB.Create(&cat).Error
}

func (s *CategoryService) Update(id int64, d dto.CategoryDTO) error {
	result := database.DB.Model(&models.Category{}).Where("id = ?", id).Updates(map[string]interface{}{
		"name":       d.Name,
		"icon":       d.Icon,
		"sort_order": d.SortOrder,
		"status":     d.Status,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete 删除分类，先将引用此分类的短剧 category_id 置空，再删除分类
func (s *CategoryService) Delete(id int64) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Drama{}).Where("category_id = ?", id).
			Update("category_id", nil).Error; err != nil {
			return err
		}
		result := tx.Delete(&models.Category{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
