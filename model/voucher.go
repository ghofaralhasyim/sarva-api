package model

import (
	"time"

	"gorm.io/gorm"
)

type VoucherType string

const (
	VoucherTypePercentage VoucherType = "percentage"
	VoucherTypeAbsolute   VoucherType = "absolute"
)

type Voucher struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Code            string         `gorm:"uniqueIndex;not null" json:"code"`
	Type            VoucherType    `gorm:"type:varchar(20);not null" json:"type"`
	Value           float64        `gorm:"not null" json:"value"`
	MaxUsage        int            `gorm:"not null" json:"max_usage"`
	CurrentUsage    int            `gorm:"default:0" json:"current_usage"`
	OneTimePerPhone bool           `gorm:"default:false" json:"one_time_per_phone"`
	CanUseMultiple  bool           `gorm:"default:false" json:"can_use_multiple"`
	ApplicableRooms string         `gorm:"type:text" json:"applicable_rooms"` // JSON array of room IDs, empty = all rooms
	MaxValue        *float64       `json:"max_value"`
	MinimumPurchase float64        `gorm:"default:0" json:"minimum_purchase"`
	MinimumNights   int            `gorm:"default:0" json:"minimum_nights"`
	ExpiresAt       time.Time      `gorm:"not null;index" json:"expires_at"`
	IsActive        bool           `gorm:"default:true" json:"is_active"`
	Description     string         `json:"description"`
}

type VoucherUsage struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	VoucherID   uint           `gorm:"not null;index" json:"voucher_id"`
	Voucher     Voucher        `json:"voucher,omitempty"`
	BookingID   uint           `gorm:"not null;index" json:"booking_id"`
	PhoneNumber string         `gorm:"not null;index" json:"phone_number"`
	UsedAt      time.Time      `gorm:"not null" json:"used_at"`
}

type VoucherListQuery struct {
	Page  int
	Limit int

	// "status" options:
	// - "" (all)
	// - "active" | "inactive"
	// - "expired" | "valid" (based on ExpiresAt and current time)
	Status string

	Search string // code or id (optional)

	SortBy  string // created_at | expires_at | updated_at | id
	SortDir string // asc | desc
}
