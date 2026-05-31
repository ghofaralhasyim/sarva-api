package service

import (
	"errors"
	"sarvaapi/model"
	"sarvaapi/repository"
)

type RoomService struct {
	roomRepo *repository.RoomRepository
}

func NewRoomService(roomRepo *repository.RoomRepository) *RoomService {
	return &RoomService{roomRepo: roomRepo}
}

type UpdateRoomRequest struct {
	Name               string  `json:"name" binding:"required"`
	Description        string  `json:"description"`
	Capacity           int     `json:"capacity" binding:"required,gt=0"`
	PricePerNight      float64 `json:"price_per_night" binding:"required,gt=0"`
	PriceWithBreakfast float64 `json:"price_with_breakfast" binding:"required,gt=0"`
	TotalStock         int     `json:"total_stock" binding:"required,gt=0"`
}

func (s *RoomService) UpdateRoom(id uint, req UpdateRoomRequest) (*model.Room, error) {
	// Check if room exists
	room, err := s.roomRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("room not found")
	}

	// Validate price with breakfast should be >= price per night
	if req.PriceWithBreakfast < req.PricePerNight {
		return nil, errors.New("price with breakfast must be greater than or equal to price per night")
	}

	// Update room fields
	room.Name = req.Name
	room.Description = req.Description
	room.Capacity = req.Capacity
	room.PricePerNight = req.PricePerNight
	room.PriceWithBreakfast = req.PriceWithBreakfast
	room.TotalStock = req.TotalStock

	// Save to database
	if err := s.roomRepo.Update(room); err != nil {
		return nil, errors.New("failed to update room")
	}

	// Return updated room
	return s.roomRepo.GetByID(id)
}
