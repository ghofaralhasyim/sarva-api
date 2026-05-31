package repository

import (
	"time"

	"gorm.io/gorm"

	"sarvaapi/model"
)

type PasswordResetRepository struct {
	db *gorm.DB
}

func NewPasswordResetRepository(db *gorm.DB) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

func (r *PasswordResetRepository) Create(token *model.PasswordResetToken) error {
	return r.db.Create(token).Error
}

func (r *PasswordResetRepository) FindValidByHash(tokenHash string, now time.Time) (*model.PasswordResetToken, error) {
	var t model.PasswordResetToken
	err := r.db.
		Where("token_hash = ?", tokenHash).
		Where("expires_at > ?", now).
		Where("used_at IS NULL").
		First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *PasswordResetRepository) MarkUsed(id uint, usedAt time.Time) error {
	return r.db.Model(&model.PasswordResetToken{}).
		Where("id = ?", id).
		Update("used_at", usedAt).Error
}

func (r *PasswordResetRepository) InvalidateAllForUser(userID uint, usedAt time.Time) error {
	return r.db.Model(&model.PasswordResetToken{}).
		Where("user_id = ?", userID).
		Where("used_at IS NULL").
		Update("used_at", usedAt).Error
}
