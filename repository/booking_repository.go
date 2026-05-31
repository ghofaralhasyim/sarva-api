package repository

import (
	"context"
	"fmt"
	"math"
	"sarvaapi/model"
	"strings"

	"gorm.io/gorm"
)

type BookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(booking *model.Booking) error {
	return r.db.Create(booking).Error
}

func (r *BookingRepository) GetAll(ctx context.Context, q model.ParamQuery) (model.PaginatedResult[model.Booking], error) {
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
		"created_at":     "bookings.created_at",
		"check_in_date":  "bookings.check_in_date",
		"check_out_date": "bookings.check_out_date",
		"total_amount":   "bookings.total_amount",
		"status":         "bookings.status",
		"id":             "bookings.id",
	}

	sortCol, ok := allowedSort[strings.ToLower(q.SortBy)]
	if !ok || sortCol == "" {
		sortCol = "bookings.created_at"
	}

	sortDir := strings.ToLower(q.SortDir)
	if sortDir != "asc" && sortDir != "desc" {
		sortDir = "desc"
	}

	base := r.db.WithContext(ctx).Model(&model.Booking{}).Preload("Room").Preload("Payment").Preload("BookingExtras.ExtraOption")

	if strings.TrimSpace(q.Status) != "" {
		base = base.Where("bookings.status = ?", q.Status)
	}

	if s := strings.TrimSpace(q.Search); s != "" {
		var id uint
		_, err := fmt.Sscanf(s, "%d", &id)
		if err == nil && id > 0 {
			base = base.Where("bookings.id = ? OR bookings.booking_code LIKE ?", id, "%"+s+"%")
		} else {
			base = base.Where("bookings.booking_code LIKE ?", "%"+s+"%")
		}
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return model.PaginatedResult[model.Booking]{}, err
	}

	offset := (q.Page - 1) * q.Limit

	var bookings []model.Booking
	err := base.
		Order(sortCol + " " + sortDir).
		Limit(q.Limit).
		Offset(offset).
		Find(&bookings).Error
	if err != nil {
		return model.PaginatedResult[model.Booking]{}, err
	}

	totalPages := 0
	if q.Limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(q.Limit)))
	}

	return model.PaginatedResult[model.Booking]{
		Data:       bookings,
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (r *BookingRepository) GetByID(id uint) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.Preload("Room").Preload("Payment").Preload("BookingExtras.ExtraOption").First(&booking, id).Error
	return &booking, err
}

func (r *BookingRepository) GetByCode(code string) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.Preload("Room").Preload("Payment").Preload("BookingExtras.ExtraOption").Where("booking_code = ?", code).First(&booking).Error
	return &booking, err
}

func (r *BookingRepository) Update(booking *model.Booking) error {
	return r.db.Save(booking).Error
}

func (r *BookingRepository) UpdateStatus(id uint, status model.BookingStatus) error {
	return r.db.Model(&model.Booking{}).Where("id = ?", id).Update("status", status).Error
}

func (r *BookingRepository) Delete(id uint) error {
	return r.db.Delete(&model.Booking{}, id).Error
}

func (r *BookingRepository) BeginTx() *gorm.DB {
	return r.db.Begin()
}
