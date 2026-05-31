package service

import (
	"errors"
	"sarvaapi/config"
	"sarvaapi/model"
	"sarvaapi/repository"
	"time"
)

type PaymentService struct {
	paymentRepo  *repository.PaymentRepository
	bookingRepo  *repository.BookingRepository
	emailService *EmailService
	config       *config.Config
}

func NewPaymentService(
	paymentRepo *repository.PaymentRepository,
	bookingRepo *repository.BookingRepository,
	emailService *EmailService,
	config *config.Config,
) *PaymentService {
	return &PaymentService{
		paymentRepo:  paymentRepo,
		bookingRepo:  bookingRepo,
		emailService: emailService,
		config:       config,
	}
}

func (s *PaymentService) ProcessXenditCallback(invoiceID string, status string) error {
	payment, err := s.paymentRepo.GetByXenditInvoiceID(invoiceID)
	if err != nil {
		return errors.New("payment not found")
	}

	booking, err := s.bookingRepo.GetByID(payment.BookingID)
	if err != nil {
		return errors.New("booking not found")
	}

	now := time.Now()

	switch status {
	case "PAID", "SETTLED":
		payment.Status = model.PaymentStatusPaid
		payment.PaidAt = &now
		booking.Status = model.BookingStatusConfirmed

		if err := s.paymentRepo.Update(payment); err != nil {
			return err
		}
		if err := s.bookingRepo.Update(booking); err != nil {
			return err
		}

		// Send payment receipt email
		go s.emailService.SendPaymentReceipt(booking, payment)

	case "EXPIRED":
		payment.Status = model.PaymentStatusExpired
		booking.Status = model.BookingStatusExpired

		if err := s.paymentRepo.Update(payment); err != nil {
			return err
		}
		if err := s.bookingRepo.Update(booking); err != nil {
			return err
		}
	}

	return nil
}
