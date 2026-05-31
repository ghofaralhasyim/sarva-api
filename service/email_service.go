package service

import (
	"fmt"
	"net/smtp"
	"sarvaapi/config"
	"sarvaapi/model"
)

type EmailService struct {
	config *config.Config
}

func NewEmailService(config *config.Config) *EmailService {
	return &EmailService{config: config}
}

func (s *EmailService) SendBookingConfirmation(booking *model.Booking) error {
	subject := fmt.Sprintf("Booking Confirmation - %s", booking.BookingCode)

	breakfastInfo := "No Breakfast"
	if booking.IncludeBreakfast {
		breakfastInfo = "With Breakfast"
	}

	extrasInfo := ""
	if len(booking.BookingExtras) > 0 {
		extrasInfo = "\n\nExtra Services:"
		for _, extra := range booking.BookingExtras {
			extrasInfo += fmt.Sprintf("\n- %s (x%d): IDR %.2f",
				extra.ExtraOption.Name,
				extra.Quantity,
				extra.TotalPrice)
		}
	}

	body := fmt.Sprintf(`
Dear %s,

Thank you for your booking!

Booking Details:
- Booking Code: %s
- Room: %s
- Quantity: %d room(s)
- Breakfast: %s
- Check-in: %s
- Check-out: %s
- Nights: %d

Price Breakdown:
- Room Total: IDR %.2f
- Extras Total: IDR %.2f%s
- Total Amount: IDR %.2f

Please complete your payment within 24 hours:
%s

Payment will expire at: %s

Best regards,
Villa Booking Team
	`,
		booking.GuestName,
		booking.BookingCode,
		booking.Room.Name,
		booking.RoomQuantity,
		breakfastInfo,
		booking.CheckInDate.Format("2006-01-02"),
		booking.CheckOutDate.Format("2006-01-02"),
		booking.Nights,
		booking.RoomTotal,
		booking.ExtrasTotal,
		extrasInfo,
		booking.TotalAmount,
		booking.Payment.XenditInvoiceURL,
		booking.ExpiresAt.Format("2006-01-02 15:04:05"),
	)

	return s.sendEmail(booking.GuestEmail, subject, body)
}

func (s *EmailService) SendPaymentReceipt(booking *model.Booking, payment *model.Payment) error {
	subject := fmt.Sprintf("Payment Receipt - %s", booking.BookingCode)

	breakfastInfo := "No Breakfast"
	if booking.IncludeBreakfast {
		breakfastInfo = "With Breakfast"
	}

	extrasInfo := ""
	if len(booking.BookingExtras) > 0 {
		extrasInfo = "\n\nExtra Services:"
		for _, extra := range booking.BookingExtras {
			extrasInfo += fmt.Sprintf("\n- %s (x%d): IDR %.2f",
				extra.ExtraOption.Name,
				extra.Quantity,
				extra.TotalPrice)
		}
	}

	body := fmt.Sprintf(`
Dear %s,

Your payment has been received successfully!

Receipt Details:
- Booking Code: %s
- Room: %s
- Quantity: %d room(s)
- Breakfast: %s
- Check-in: %s
- Check-out: %s
- Nights: %d

Price Breakdown:
- Room Total: IDR %.2f
- Extras Total: IDR %.2f%s
- Amount Paid: IDR %.2f
- Payment Date: %s

Your booking is now confirmed. We look forward to welcoming you!

Best regards,
Villa Booking Team
	`,
		booking.GuestName,
		booking.BookingCode,
		booking.Room.Name,
		booking.RoomQuantity,
		breakfastInfo,
		booking.CheckInDate.Format("2006-01-02"),
		booking.CheckOutDate.Format("2006-01-02"),
		booking.Nights,
		booking.RoomTotal,
		booking.ExtrasTotal,
		extrasInfo,
		payment.Amount,
		payment.PaidAt.Format("2006-01-02 15:04:05"),
	)

	return s.sendEmail(booking.GuestEmail, subject, body)
}

func (s *EmailService) sendEmail(to, subject, body string) error {
	from := s.config.SMTP.From
	password := s.config.SMTP.Password

	msg := []byte(fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"\r\n"+
		"%s\r\n", from, to, subject, body))

	auth := smtp.PlainAuth("", s.config.SMTP.Username, password, s.config.SMTP.Host)
	addr := fmt.Sprintf("%s:%d", s.config.SMTP.Host, s.config.SMTP.Port)

	err := smtp.SendMail(addr, auth, from, []string{to}, msg)
	if err != nil {
		// Log error but don't fail the main operation
		fmt.Printf("Failed to send email to %s: %v\n", to, err)
	}
	return err
}
