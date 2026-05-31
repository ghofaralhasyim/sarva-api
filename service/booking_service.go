package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sarvaapi/config"
	"sarvaapi/model"
	"sarvaapi/repository"
	"strings"
	"time"
)

type BookingService struct {
	bookingRepo   *repository.BookingRepository
	roomRepo      *repository.RoomRepository
	paymentRepo   *repository.PaymentRepository
	extraRepo     *repository.ExtraOptionRepository
	voucherRepo   *repository.VoucherRepository
	xenditService *XenditService
	emailService  *EmailService
	config        *config.Config
}

func NewBookingService(
	bookingRepo *repository.BookingRepository,
	roomRepo *repository.RoomRepository,
	paymentRepo *repository.PaymentRepository,
	extraRepo *repository.ExtraOptionRepository,
	voucherRepo *repository.VoucherRepository,
	xenditService *XenditService,
	emailService *EmailService,
	config *config.Config,
) *BookingService {
	return &BookingService{
		bookingRepo:   bookingRepo,
		roomRepo:      roomRepo,
		paymentRepo:   paymentRepo,
		extraRepo:     extraRepo,
		voucherRepo:   voucherRepo,
		xenditService: xenditService,
		emailService:  emailService,
		config:        config,
	}
}

type ExtraOptionRequest struct {
	ExtraOptionID uint `json:"extra_option_id" binding:"required"`
	Quantity      int  `json:"quantity" binding:"required,min=1"`
}

type CreateBookingRequest struct {
	RoomID             uint                 `json:"room_id" binding:"required"`
	RoomQuantity       int                  `json:"room_quantity" binding:"required,min=1"`
	IncludeBreakfast   bool                 `json:"include_breakfast"`
	VoucherCodes       []string             `json:"voucher_codes"`
	ExtraOptions       []ExtraOptionRequest `json:"extra_options"`
	GuestName          string               `json:"guest_name" binding:"required"`
	GuestEmail         string               `json:"guest_email" binding:"required,email"`
	GuestPhone         string               `json:"guest_phone" binding:"required"`
	CheckInDate        time.Time            `json:"check_in_date" binding:"required"`
	CheckOutDate       time.Time            `json:"check_out_date" binding:"required"`
	ETA                string               `json:"eta"`
	DietaryRestriction string               `json:"dietary_restriction" binding:"required"`
}

func (s *BookingService) CreateBooking(req CreateBookingRequest) (*model.Booking, error) {
	// Validate dates
	if req.CheckInDate.Before(time.Now()) {
		return nil, errors.New("check-in date cannot be in the past")
	}
	if req.CheckOutDate.Before(req.CheckInDate) {
		return nil, errors.New("check-out date must be after check-in date")
	}

	nights := int(req.CheckOutDate.Sub(req.CheckInDate).Hours() / 24)
	if nights < 1 {
		return nil, errors.New("minimum booking is 1 night")
	}

	// Validate room quantity
	if req.RoomQuantity < 1 {
		return nil, errors.New("room quantity must be at least 1")
	}

	// Start transaction with pessimistic locking
	tx := s.bookingRepo.BeginTx()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Lock room row for update
	room, err := s.roomRepo.GetByIDWithLock(tx, req.RoomID)
	if err != nil {
		tx.Rollback()
		return nil, errors.New("room not found")
	}

	// Validate room quantity doesn't exceed total stock
	if req.RoomQuantity > room.TotalStock {
		tx.Rollback()
		return nil, fmt.Errorf("room quantity (%d) exceeds total stock (%d)", req.RoomQuantity, room.TotalStock)
	}

	// Check availability with lock held
	available, err := s.roomRepo.CheckAvailability(req.RoomID, req.CheckInDate, req.CheckOutDate)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	// Validate requested quantity is available
	if available < req.RoomQuantity {
		tx.Rollback()
		return nil, fmt.Errorf("only %d room(s) available for selected dates, but you requested %d", available, req.RoomQuantity)
	}

	// Calculate room total based on breakfast option
	pricePerNight := room.PricePerNight
	if req.IncludeBreakfast {
		pricePerNight = room.PriceWithBreakfast
	}
	roomTotal := pricePerNight * float64(nights) * float64(req.RoomQuantity)

	// Create booking
	booking := &model.Booking{
		BookingCode:        generateBookingCode(),
		RoomID:             req.RoomID,
		RoomQuantity:       req.RoomQuantity,
		IncludeBreakfast:   req.IncludeBreakfast,
		GuestName:          req.GuestName,
		GuestEmail:         req.GuestEmail,
		GuestPhone:         req.GuestPhone,
		CheckInDate:        req.CheckInDate,
		CheckOutDate:       req.CheckOutDate,
		Nights:             nights,
		RoomTotal:          roomTotal,
		ExtrasTotal:        0,
		VoucherDiscount:    0,
		TotalAmount:        roomTotal,
		Status:             model.BookingStatusPending,
		ExpiresAt:          time.Now().Add(s.config.PaymentExpiration),
		ETA:                req.ETA,
		DietaryRestriction: req.DietaryRestriction,
	}

	if err := tx.Create(booking).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Process extra options if provided
	if len(req.ExtraOptions) > 0 {
		extraIDs := make([]uint, len(req.ExtraOptions))
		for i, e := range req.ExtraOptions {
			extraIDs[i] = e.ExtraOptionID
		}

		extras, err := s.extraRepo.GetByIDs(extraIDs)
		if err != nil {
			tx.Rollback()
			return nil, errors.New("failed to fetch extra options")
		}

		if len(extras) != len(req.ExtraOptions) {
			tx.Rollback()
			return nil, errors.New("some extra options not found or inactive")
		}

		// Create map for quick lookup
		extraMap := make(map[uint]*model.ExtraOption)
		for i := range extras {
			extraMap[extras[i].ID] = &extras[i]
		}

		var extrasTotal float64
		for _, reqExtra := range req.ExtraOptions {
			extra := extraMap[reqExtra.ExtraOptionID]

			// Calculate total price based on pricing type
			var totalPrice float64
			switch extra.PricingType {
			case "per_booking":
				totalPrice = extra.Price * float64(reqExtra.Quantity)
			case "per_room":
				totalPrice = extra.Price * float64(reqExtra.Quantity) * float64(req.RoomQuantity)
			case "per_night":
				totalPrice = extra.Price * float64(reqExtra.Quantity) * float64(nights)
			default:
				totalPrice = extra.Price * float64(reqExtra.Quantity)
			}

			bookingExtra := &model.BookingExtra{
				BookingID:     booking.ID,
				ExtraOptionID: extra.ID,
				Quantity:      reqExtra.Quantity,
				Price:         extra.Price,
				TotalPrice:    totalPrice,
			}

			if err := tx.Create(bookingExtra).Error; err != nil {
				tx.Rollback()
				return nil, err
			}

			extrasTotal += totalPrice
		}

		booking.ExtrasTotal = extrasTotal
		booking.TotalAmount = roomTotal + extrasTotal
	}

	// Process vouchers if provided
	var totalVoucherDiscount float64
	var appliedVoucherCodes []string
	var appliedVouchers []model.Voucher

	if len(req.VoucherCodes) > 0 {
		subtotal := booking.RoomTotal + booking.ExtrasTotal
		remainingAmount := subtotal

		// Track which vouchers allow multiple use
		hasNonMultipleVoucher := false

		for _, voucherCode := range req.VoucherCodes {
			code := strings.ToUpper(strings.TrimSpace(voucherCode))
			voucher, err := s.voucherRepo.GetByCode(code)
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("voucher '%s' not found", code)
			}

			// Check if voucher can be used with other vouchers
			if hasNonMultipleVoucher || (!voucher.CanUseMultiple && len(appliedVoucherCodes) > 0) {
				tx.Rollback()
				return nil, fmt.Errorf("voucher '%s' cannot be combined with other vouchers", code)
			}

			if !voucher.CanUseMultiple {
				hasNonMultipleVoucher = true
			}

			// Check if voucher is applicable to this room
			if voucher.ApplicableRooms != "" {
				var roomIDs []uint
				if err := json.Unmarshal([]byte(voucher.ApplicableRooms), &roomIDs); err == nil {
					found := false
					for _, rid := range roomIDs {
						if rid == req.RoomID {
							found = true
							break
						}
					}
					if !found {
						tx.Rollback()
						return nil, fmt.Errorf("voucher '%s' is not applicable to this room", code)
					}
				}
			}

			// Validate voucher (active, expired, usage limit, phone usage)
			valid, message := s.voucherRepo.IsValid(voucher, req.GuestPhone)
			if !valid {
				tx.Rollback()
				return nil, fmt.Errorf("voucher '%s': %s", code, message)
			}

			// Check minimum purchase requirement (based on original subtotal)
			if voucher.MinimumPurchase > 0 && subtotal < voucher.MinimumPurchase {
				tx.Rollback()
				return nil, fmt.Errorf("voucher '%s' requires minimum purchase of IDR %.2f", code, voucher.MinimumPurchase)
			}

			// Check minimum nights requirement
			if voucher.MinimumNights > 0 && nights < voucher.MinimumNights {
				tx.Rollback()
				return nil, fmt.Errorf("voucher '%s' requires minimum %d night(s)", code, voucher.MinimumNights)
			}

			// Calculate discount for this voucher
			var voucherDiscount float64
			if voucher.Type == model.VoucherTypePercentage {
				voucherDiscount = remainingAmount * (voucher.Value / 100)

				if voucher.MaxValue != nil && voucherDiscount > *voucher.MaxValue {
					voucherDiscount = *voucher.MaxValue
				}
			} else {
				voucherDiscount = voucher.Value
			}

			// Discount cannot exceed remaining amount
			if voucherDiscount > remainingAmount {
				voucherDiscount = remainingAmount
			}

			totalVoucherDiscount += voucherDiscount
			remainingAmount -= voucherDiscount
			appliedVoucherCodes = append(appliedVoucherCodes, code)
			appliedVouchers = append(appliedVouchers, *voucher)

			// Increment voucher usage
			if err := s.voucherRepo.IncrementUsage(tx, voucher.ID); err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("failed to update voucher '%s' usage", code)
			}

			// Create voucher usage record
			voucherUsage := &model.VoucherUsage{
				VoucherID:   voucher.ID,
				BookingID:   booking.ID,
				PhoneNumber: req.GuestPhone,
				UsedAt:      time.Now(),
			}
			if err := s.voucherRepo.CreateUsage(tx, voucherUsage); err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("failed to record voucher '%s' usage", code)
			}

			// If remaining amount is 0, stop processing more vouchers
			if remainingAmount <= 0 {
				break
			}
		}

		// Update booking with voucher info
		if len(appliedVoucherCodes) > 0 {
			voucherCodesJSON, _ := json.Marshal(appliedVoucherCodes)
			booking.VoucherCodes = string(voucherCodesJSON)
			booking.VoucherDiscount = totalVoucherDiscount
			booking.TotalAmount = subtotal - totalVoucherDiscount
		}
	}

	// Update booking totals
	if err := tx.Save(booking).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Tax and service fee calculation
	// tax 11% and service 10% of total booking amount (including extras)
	tax := booking.TotalAmount * 11 / 100
	serviceFee := booking.TotalAmount * 10 / 100

	booking.TotalAmount += tax
	booking.TotalAmount += serviceFee

	// Create Xendit invoice
	invoice, err := s.xenditService.CreateInvoice(booking)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create payment invoice: %v", err)
	}

	// Create payment record
	payment := &model.Payment{
		BookingID:        booking.ID,
		Amount:           booking.TotalAmount,
		Status:           model.PaymentStatusPending,
		XenditInvoiceID:  invoice.ID,
		XenditInvoiceURL: invoice.InvoiceURL,
		ExpiresAt:        booking.ExpiresAt,
	}

	if err := tx.Create(payment).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Load relationships
	booking.Room = *room
	booking.Payment = payment
	booking.AppliedVouchers = appliedVouchers

	// Reload booking extras with relationships
	if err, _ := s.bookingRepo.GetByID(booking.ID); err == nil {
		loadedBooking, _ := s.bookingRepo.GetByID(booking.ID)
		booking.BookingExtras = loadedBooking.BookingExtras
	}

	// Send confirmation email
	go s.emailService.SendBookingConfirmation(booking)

	return booking, nil
}

func (s *BookingService) GetBooking(id uint) (*model.Booking, error) {
	return s.bookingRepo.GetByID(id)
}

func (s *BookingService) GetAllBookings(ctx context.Context, query model.ParamQuery) (model.PaginatedResult[model.Booking], error) {
	return s.bookingRepo.GetAll(ctx, query)
}

func (s *BookingService) GetBookingByCode(id string) (*model.Booking, error) {
	return s.bookingRepo.GetByCode(id)
}

func (s *BookingService) DeleteBooking(id uint) error {
	// Get booking first to check if it can be deleted
	booking, err := s.bookingRepo.GetByID(id)
	if err != nil {
		return errors.New("booking not found")
	}

	// Only allow deletion of pending or expired bookings
	if booking.Status == model.BookingStatusConfirmed {
		return errors.New("cannot delete confirmed booking")
	}

	// Soft delete the booking
	return s.bookingRepo.Delete(id)
}

func generateBookingCode() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 10)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
