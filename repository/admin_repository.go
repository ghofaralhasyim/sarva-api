package repository

import (
	"sarvaapi/model"

	"gorm.io/gorm"
)

type AdminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) GetByUsername(username string) (*model.Admin, error) {
	var admin model.Admin
	err := r.db.Where("username = ? AND is_active = ?", username, true).First(&admin).Error
	return &admin, err
}

func (r *AdminRepository) GetByEmail(email string) (*model.Admin, error) {
	var admin model.Admin
	err := r.db.Where("email = ? AND is_active = ?", email, true).First(&admin).Error
	return &admin, err
}

func (r *AdminRepository) Create(admin *model.Admin) error {
	return r.db.Create(admin).Error
}

func (r *AdminRepository) FindByID(id uint) (*model.Admin, error) {
	var u model.Admin
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *AdminRepository) UpdatePasswordHash(id uint, passwordHash string) error {
	return r.db.Model(&model.Admin{}).
		Where("id = ?", id).
		Update("password", passwordHash).Error
}
