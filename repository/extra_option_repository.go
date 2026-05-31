package repository

import (
	"sarvaapi/model"

	"gorm.io/gorm"
)

type ExtraOptionRepository struct {
	db *gorm.DB
}

func NewExtraOptionRepository(db *gorm.DB) *ExtraOptionRepository {
	return &ExtraOptionRepository{db: db}
}

func (r *ExtraOptionRepository) GetAll() ([]model.ExtraOption, error) {
	var extras []model.ExtraOption
	err := r.db.Where("is_active = ?", true).Find(&extras).Error
	return extras, err
}

func (r *ExtraOptionRepository) GetByID(id uint) (*model.ExtraOption, error) {
	var extra model.ExtraOption
	err := r.db.Where("is_active = ?", true).First(&extra, id).Error
	return &extra, err
}

func (r *ExtraOptionRepository) GetByIDs(ids []uint) ([]model.ExtraOption, error) {
	var extras []model.ExtraOption
	err := r.db.Where("id IN ? AND is_active = ?", ids, true).Find(&extras).Error
	return extras, err
}
