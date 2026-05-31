package repository

import (
	"sarvaapi/model"

	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment *model.Payment) error {
	return r.db.Create(payment).Error
}

func (r *PaymentRepository) GetByBookingID(bookingID uint) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.Where("booking_id = ?", bookingID).First(&payment).Error
	return &payment, err
}

func (r *PaymentRepository) GetByXenditInvoiceID(invoiceID string) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.Where("xendit_invoice_id = ?", invoiceID).First(&payment).Error
	return &payment, err
}

func (r *PaymentRepository) Update(payment *model.Payment) error {
	return r.db.Save(payment).Error
}
