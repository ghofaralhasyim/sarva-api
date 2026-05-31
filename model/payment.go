package model

import (
	"time"

	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusPaid    PaymentStatus = "paid"
	PaymentStatusFailed  PaymentStatus = "failed"
	PaymentStatusExpired PaymentStatus = "expired"
)

type Payment struct {
	ID               uint           `gorm:"primarykey" json:"id"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
	BookingID        uint           `gorm:"uniqueIndex;not null" json:"booking_id"`
	Amount           float64        `gorm:"not null" json:"amount"`
	Status           PaymentStatus  `gorm:"type:varchar(20);default:'pending'" json:"status"`
	XenditInvoiceID  string         `gorm:"uniqueIndex" json:"xendit_invoice_id"`
	XenditInvoiceURL string         `json:"xendit_invoice_url"`
	PaidAt           *time.Time     `json:"paid_at,omitempty"`
	ExpiresAt        time.Time      `json:"expires_at"`
}
