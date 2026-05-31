package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sarvaapi/model"
	"sarvaapi/repository"
	"strings"
	"time"
)

type VoucherService struct {
	voucherRepo *repository.VoucherRepository
}

func NewVoucherService(voucherRepo *repository.VoucherRepository) *VoucherService {
	return &VoucherService{voucherRepo: voucherRepo}
}

type CreateVoucherRequest struct {
	Code            string            `json:"code" binding:"required"`
	Type            model.VoucherType `json:"type" binding:"required,oneof=percentage absolute"`
	Value           float64           `json:"value" binding:"required,gt=0"`
	MaxUsage        int               `json:"max_usage" binding:"required,gt=0"`
	MaxValue        float64           `json:"max_value"`
	OneTimePerPhone bool              `json:"one_time_per_phone"`
	CanUseMultiple  bool              `json:"can_use_multiple"`
	ApplicableRooms []uint            `json:"applicable_rooms"`
	MinimumPurchase float64           `json:"minimum_purchase" binding:"min=0"`
	MinimumNights   int               `json:"minimum_nights" binding:"min=0"`
	ExpiresAt       time.Time         `json:"expires_at" binding:"required"`
	Description     string            `json:"description"`
}

type UpdateVoucherRequest struct {
	Code            *string            `json:"code"`
	Type            *model.VoucherType `json:"type" binding:"omitempty,oneof=percentage absolute"`
	Value           *float64           `json:"value" binding:"omitempty,gt=0"`
	MaxUsage        *int               `json:"max_usage" binding:"omitempty,gt=0"`
	MaxValue        *float64           `json:"max_value"`
	OneTimePerPhone *bool              `json:"one_time_per_phone"`
	CanUseMultiple  *bool              `json:"can_use_multiple"`
	ApplicableRooms *[]uint            `json:"applicable_rooms"`
	MinimumPurchase *float64           `json:"minimum_purchase" binding:"omitempty,min=0"`
	MinimumNights   *int               `json:"minimum_nights" binding:"omitempty,min=0"`
	ExpiresAt       *time.Time         `json:"expires_at"`
	IsActive        *bool              `json:"is_active"`
	Description     *string            `json:"description"`
}

type ValidateVoucherRequest struct {
	Code        string  `json:"code" binding:"required"`
	Phone       string  `json:"phone"`
	TotalAmount float64 `json:"total_amount" binding:"required,gt=0"`
	Nights      int     `json:"nights" binding:"required,gt=0"`
}

type ValidateVoucherResponse struct {
	Valid   bool           `json:"valid"`
	Message string         `json:"message,omitempty"`
	Voucher *model.Voucher `json:"voucher,omitempty"`
}

func (s *VoucherService) CreateVoucher(req CreateVoucherRequest) (*model.Voucher, error) {
	// Validate voucher type and value
	if req.Type == model.VoucherTypePercentage {
		if req.Value > 100 {
			return nil, errors.New("percentage value cannot exceed 100")
		}
	}

	// Normalize code to uppercase
	code := strings.ToUpper(strings.TrimSpace(req.Code))

	// Check if code already exists
	if _, err := s.voucherRepo.GetByCodeUnscoped(code); err == nil {
		return nil, errors.New(fmt.Sprintf(`voucher code "%s" already used`, code))
	}

	// Convert applicable rooms to JSON
	var applicableRoomsJSON string
	if len(req.ApplicableRooms) > 0 {
		jsonData, err := json.Marshal(req.ApplicableRooms)
		if err != nil {
			return nil, errors.New("invalid applicable rooms data")
		}
		applicableRoomsJSON = string(jsonData)
	}

	voucher := &model.Voucher{
		Code:            code,
		Type:            req.Type,
		Value:           req.Value,
		MaxUsage:        req.MaxUsage,
		CurrentUsage:    0,
		OneTimePerPhone: req.OneTimePerPhone,
		CanUseMultiple:  req.CanUseMultiple,
		ApplicableRooms: applicableRoomsJSON,
		MinimumPurchase: req.MinimumPurchase,
		MinimumNights:   req.MinimumNights,
		ExpiresAt:       req.ExpiresAt,
		IsActive:        true,
		Description:     req.Description,
		MaxValue:        &req.MaxValue,
	}

	if req.MaxValue == 0 {
		voucher.MaxValue = nil
	}

	if err := s.voucherRepo.Create(voucher); err != nil {
		return nil, errors.New("failed to create voucher")
	}

	return voucher, nil
}

func (s *VoucherService) UpdateVoucher(id uint, req UpdateVoucherRequest) (*model.Voucher, error) {
	// Get existing voucher
	_, err := s.voucherRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("voucher not found")
	}

	updates := map[string]interface{}{}

	if req.Code != nil && *req.Code != "" {
		code := strings.ToUpper(strings.TrimSpace(*req.Code))
		if existing, err := s.voucherRepo.GetByCode(code); err == nil && existing.ID != id {
			return nil, errors.New("voucher code already exists")
		}
		updates["code"] = code
	}

	if req.Type != nil {
		updates["type"] = *req.Type
	}

	if req.Value != nil {
		updates["value"] = *req.Value
	}

	if req.MaxUsage != nil {
		updates["max_usage"] = *req.MaxUsage
	}

	if req.ExpiresAt != nil {
		updates["expires_at"] = *req.ExpiresAt
	}

	if req.CanUseMultiple != nil {
		updates["can_use_multiple"] = *req.CanUseMultiple
	}

	if req.ApplicableRooms != nil {
		if len(*req.ApplicableRooms) > 0 {
			jsonData, _ := json.Marshal(*req.ApplicableRooms)
			updates["applicable_rooms"] = string(jsonData)
		} else {
			updates["applicable_rooms"] = ""
		}
	}

	if req.MaxValue != nil {
		updates["max_value"] = req.MaxValue
	}

	updates["updated_at"] = time.Now()

	if err := s.voucherRepo.UpdateFields(id, updates); err != nil {
		return nil, err
	}

	return s.voucherRepo.GetByID(id)
}

func (s *VoucherService) ValidateVoucher(req ValidateVoucherRequest) (*ValidateVoucherResponse, error) {
	code := strings.ToUpper(strings.TrimSpace(req.Code))

	voucher, err := s.voucherRepo.GetByCode(code)
	if err != nil {
		return &ValidateVoucherResponse{
			Valid:   false,
			Message: "voucher not found",
		}, nil
	}

	// Check basic validity (active, expired, usage limit, phone usage)
	valid, message := s.voucherRepo.IsValid(voucher, req.Phone)
	if !valid {
		return &ValidateVoucherResponse{
			Valid:   false,
			Message: message,
		}, nil
	}

	// Check minimum purchase requirement
	if voucher.MinimumPurchase > 0 && req.TotalAmount < voucher.MinimumPurchase {
		return &ValidateVoucherResponse{
			Valid:   false,
			Message: fmt.Sprintf("minimum purchase of IDR %.2f required", voucher.MinimumPurchase),
		}, nil
	}

	// Check minimum nights requirement
	if voucher.MinimumNights > 0 && req.Nights < voucher.MinimumNights {
		return &ValidateVoucherResponse{
			Valid:   false,
			Message: fmt.Sprintf("minimum %d night(s) required", voucher.MinimumNights),
		}, nil
	}

	return &ValidateVoucherResponse{
		Valid:   true,
		Voucher: voucher,
	}, nil
}

func (s *VoucherService) CalculateDiscount(voucher *model.Voucher, totalAmount float64) float64 {
	var discount float64

	if voucher.Type == model.VoucherTypePercentage {
		discount = totalAmount * (voucher.Value / 100)
	} else {
		discount = voucher.Value
	}

	// Discount cannot exceed total amount
	if discount > totalAmount {
		discount = totalAmount
	}

	return discount
}

func (s *VoucherService) GetAllVouchers(ctx context.Context, req model.VoucherListQuery) (model.PaginatedResult[model.Voucher], error) {
	return s.voucherRepo.GetAll(ctx, req)
}

func (s *VoucherService) GetVoucherByID(id uint) (*model.Voucher, error) {
	return s.voucherRepo.GetByID(id)
}

func (s *VoucherService) DeleteVoucher(id uint) error {
	return s.voucherRepo.Delete(id)
}
