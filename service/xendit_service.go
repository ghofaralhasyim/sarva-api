package service

import (
	"context"
	"fmt"
	"sarvaapi/config"
	"sarvaapi/model"
	"time"

	"github.com/xendit/xendit-go/v5"
	"github.com/xendit/xendit-go/v5/invoice"
)

type XenditService struct {
	config *config.Config
	client *xendit.APIClient
}

func NewXenditService(config *config.Config) *XenditService {
	xenditClient := xendit.NewClient(config.XenditAPIKey)

	return &XenditService{
		config: config,
		client: xenditClient,
	}
}

type XenditInvoiceResponse struct {
	ID         string    `json:"id"`
	ExternalID string    `json:"external_id"`
	Status     string    `json:"status"`
	Amount     float64   `json:"amount"`
	InvoiceURL string    `json:"invoice_url"`
	ExpiryDate time.Time `json:"expiry_date"`
}

func (s *XenditService) CreateInvoice(booking *model.Booking) (*XenditInvoiceResponse, error) {
	ctx := context.Background()

	description := fmt.Sprintf("Villa Booking - %s (%d room(s) x %d night(s))",
		booking.Room.Name,
		booking.RoomQuantity,
		booking.Nights)

	// Calculate invoice duration in seconds
	duration := int32(s.config.PaymentExpiration.Seconds())

	// Prepare invoice request
	createInvoiceRequest := *invoice.NewCreateInvoiceRequest(
		booking.BookingCode,
		booking.TotalAmount,
	)

	// Set optional fields
	createInvoiceRequest.SetPayerEmail(booking.GuestEmail)
	createInvoiceRequest.SetDescription(description)
	createInvoiceRequest.SetInvoiceDuration(fmt.Sprintf("%d", duration))
	createInvoiceRequest.SetSuccessRedirectUrl(fmt.Sprintf("%s/booking/%s/success", s.config.FrontendURL, booking.BookingCode))
	createInvoiceRequest.SetFailureRedirectUrl(fmt.Sprintf("%s/booking/%s/failed", s.config.FrontendURL, booking.BookingCode))

	// Set customer details
	customerObject := invoice.NewCustomerObject()
	customerObject.SetGivenNames(booking.GuestName)
	customerObject.SetEmail(booking.GuestEmail)
	customerObject.SetMobileNumber(booking.GuestPhone)
	createInvoiceRequest.SetCustomer(*customerObject)

	// Create invoice using the API client
	resp, httpResp, err := s.client.InvoiceApi.CreateInvoice(ctx).
		CreateInvoiceRequest(createInvoiceRequest).
		Execute()

	if httpResp != nil {
		defer httpResp.Body.Close()
	}

	if err != nil {
		return nil, fmt.Errorf("xendit API error: %v", err)
	}

	// Parse response
	invoiceResponse := &XenditInvoiceResponse{
		ID:         resp.GetId(),
		ExternalID: resp.GetExternalId(),
		Status:     string(resp.GetStatus()),
		Amount:     resp.GetAmount(),
		InvoiceURL: resp.GetInvoiceUrl(),
		ExpiryDate: resp.GetExpiryDate(),
	}

	return invoiceResponse, nil
}

type XenditCallbackPayload struct {
	ID         string  `json:"id"`
	ExternalID string  `json:"external_id"`
	Status     string  `json:"status"`
	Amount     float64 `json:"amount"`
	PaidAt     string  `json:"paid_at"`
}

func (s *XenditService) VerifyCallback(callbackToken string) bool {
	return callbackToken == s.config.XenditWebhookToken
}
