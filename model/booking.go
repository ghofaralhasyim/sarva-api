package model

import (
	"time"

	"gorm.io/gorm"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusExpired   BookingStatus = "expired"
)

type Booking struct {
	ID                 uint           `gorm:"primarykey" json:"id"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
	BookingCode        string         `gorm:"uniqueIndex;not null" json:"booking_code"`
	RoomID             uint           `gorm:"not null;index" json:"room_id"`
	Room               Room           `json:"room,omitempty"`
	RoomQuantity       int            `gorm:"not null;default:1" json:"room_quantity"`
	IncludeBreakfast   bool           `gorm:"default:false" json:"include_breakfast"`
	GuestName          string         `gorm:"not null" json:"guest_name"`
	GuestEmail         string         `gorm:"not null" json:"guest_email"`
	GuestPhone         string         `gorm:"not null;index" json:"guest_phone"`
	ETA                string         `gorm:"type:varchar(12)" json:"eta"`
	CheckInDate        time.Time      `gorm:"not null;index" json:"check_in_date"`
	CheckOutDate       time.Time      `gorm:"not null;index" json:"check_out_date"`
	Nights             int            `gorm:"not null" json:"nights"`
	RoomTotal          float64        `gorm:"not null" json:"room_total"`
	ExtrasTotal        float64        `gorm:"default:0" json:"extras_total"`
	VoucherCodes       string         `gorm:"type:text" json:"voucher_codes"`
	VoucherDiscount    float64        `gorm:"default:0" json:"voucher_discount"`
	TotalAmount        float64        `gorm:"not null" json:"total_amount"`
	Status             BookingStatus  `gorm:"type:varchar(20);default:'pending';index" json:"status"`
	ExpiresAt          time.Time      `gorm:"index" json:"expires_at"`
	Payment            *Payment       `json:"payment,omitempty"`
	BookingExtras      []BookingExtra `json:"booking_extras,omitempty"`
	AppliedVouchers    []Voucher      `gorm:"-" json:"applied_vouchers,omitempty"`
	DietaryRestriction string         `gorm:"type:varchar(255)" json:"dietary_restriction"`
}

type ExtraOption struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string         `gorm:"not null;uniqueIndex" json:"name"`
	Description string         `json:"description"`
	Price       float64        `gorm:"not null" json:"price"`
	PricingType string         `gorm:"type:varchar(20);default:'per_booking'" json:"pricing_type"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
}

type BookingExtra struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	BookingID     uint           `gorm:"not null;index" json:"booking_id"`
	ExtraOptionID uint           `gorm:"not null" json:"extra_option_id"`
	ExtraOption   ExtraOption    `json:"extra_option,omitempty"`
	Quantity      int            `gorm:"not null;default:1" json:"quantity"`
	Price         float64        `gorm:"not null" json:"price"`
	TotalPrice    float64        `gorm:"not null" json:"total_price"`
}

type ParamQuery struct {
	Page    int
	Limit   int
	Search  string
	Status  string
	SortBy  string
	SortDir string
}

type PaginatedResult[T any] struct {
	Data       []T   `json:"data"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}
