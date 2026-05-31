package repository

import (
	"context"
	"fmt"
	"math"
	"sarvaapi/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

type VoucherRepository struct {
	db *gorm.DB
}

func NewVoucherRepository(db *gorm.DB) *VoucherRepository {
	return &VoucherRepository{db: db}
}

func (r *VoucherRepository) GetByCode(code string) (*model.Voucher, error) {
	var voucher model.Voucher
	err := r.db.Where("code = ? AND is_active = ?", code, true).First(&voucher).Error
	return &voucher, err
}

func (r *VoucherRepository) GetByCodeUnscoped(code string) (*model.Voucher, error) {
	var voucher model.Voucher
	err := r.db.Unscoped().Where("code = ? AND is_active = ?", code, true).First(&voucher).Error
	return &voucher, err
}

func (r *VoucherRepository) GetAll(ctx context.Context, q model.VoucherListQuery) (model.PaginatedResult[model.Voucher], error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = 20
	}
	if q.Limit > 200 {
		q.Limit = 200
	}

	allowedSort := map[string]string{
		"created_at": "vouchers.created_at",
		"updated_at": "vouchers.updated_at",
		"expires_at": "vouchers.expires_at",
		"id":         "vouchers.id",
	}
	sortCol, ok := allowedSort[strings.ToLower(q.SortBy)]
	if !ok || sortCol == "" {
		sortCol = "vouchers.created_at"
	}

	sortDir := strings.ToLower(q.SortDir)
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}

	base := r.db.WithContext(ctx).Model(&model.Voucher{})

	// ---- Filter status ----
	// Uses IsActive and/or ExpiresAt depending on status value
	now := time.Now()
	switch strings.ToLower(strings.TrimSpace(q.Status)) {
	case "active":
		base = base.Where("vouchers.is_active = ?", true)
	case "inactive":
		base = base.Where("vouchers.is_active = ?", false)
	case "expired":
		base = base.Where("vouchers.expires_at < ?", now)
	case "valid":
		base = base.Where("vouchers.expires_at >= ?", now)
		// if want only valid AND active, uncomment:
		// base = base.Where("vouchers.is_active = ?", true)
	}

	// ---- Search by code or ID (optional but useful) ----
	if s := strings.TrimSpace(q.Search); s != "" {
		// match code partial
		// if numeric -> match id too
		var id uint
		_, err := fmt.Sscanf(s, "%d", &id)
		if err == nil && id > 0 {
			base = base.Where("vouchers.id = ? OR vouchers.code LIKE ?", id, "%"+s+"%")
		} else {
			base = base.Where("vouchers.code LIKE ?", "%"+s+"%")
		}
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return model.PaginatedResult[model.Voucher]{}, err
	}

	offset := (q.Page - 1) * q.Limit

	var vouchers []model.Voucher
	if err := base.
		Order(sortCol + " " + sortDir).
		Limit(q.Limit).
		Offset(offset).
		Find(&vouchers).Error; err != nil {
		return model.PaginatedResult[model.Voucher]{}, err
	}

	totalPages := 0
	if q.Limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(q.Limit)))
	}

	return model.PaginatedResult[model.Voucher]{
		Data:       vouchers,
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (r *VoucherRepository) GetByID(id uint) (*model.Voucher, error) {
	var voucher model.Voucher
	err := r.db.First(&voucher, id).Error
	return &voucher, err
}

func (r *VoucherRepository) Create(voucher *model.Voucher) error {
	return r.db.Create(voucher).Error
}

func (r *VoucherRepository) Update(voucher *model.Voucher) error {
	return r.db.Save(voucher).Error
}

func (r *VoucherRepository) UpdateFields(id uint, data map[string]interface{}) error {
	return r.db.Model(&model.Voucher{}).
		Where("id = ?", id).
		Updates(data).Error
}

func (r *VoucherRepository) Delete(id uint) error {
	return r.db.Delete(&model.Voucher{}, id).Error
}

func (r *VoucherRepository) IncrementUsage(tx *gorm.DB, voucherID uint) error {
	return tx.Model(&model.Voucher{}).Where("id = ?", voucherID).
		UpdateColumn("current_usage", gorm.Expr("current_usage + 1")).Error
}

func (r *VoucherRepository) CheckPhoneUsage(voucherID uint, phone string) (bool, error) {
	var count int64
	err := r.db.Model(&model.VoucherUsage{}).
		Where("voucher_id = ? AND phone_number = ?", voucherID, phone).
		Count(&count).Error
	return count > 0, err
}

func (r *VoucherRepository) CreateUsage(tx *gorm.DB, usage *model.VoucherUsage) error {
	return tx.Create(usage).Error
}

func (r *VoucherRepository) IsValid(voucher *model.Voucher, phone string) (bool, string) {
	// Check if voucher is active
	if !voucher.IsActive {
		return false, "voucher is not active"
	}

	// Check if expired
	if time.Now().After(voucher.ExpiresAt) {
		return false, "voucher has expired"
	}

	// Check max usage
	if voucher.CurrentUsage >= voucher.MaxUsage {
		return false, "voucher has reached maximum usage"
	}

	// // Check one-time per phone
	// if voucher.OneTimePerPhone {
	// 	used, err := r.CheckPhoneUsage(voucher.ID, phone)
	// 	if err != nil {
	// 		return false, "failed to check voucher usage"
	// 	}
	// 	if used {
	// 		return false, "you have already used this voucher"
	// 	}
	// }

	return true, ""
}
