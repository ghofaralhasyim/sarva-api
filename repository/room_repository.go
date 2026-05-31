package repository

import (
	"fmt"
	"sarvaapi/model"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RoomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) GetAll() ([]model.Room, error) {
	var rooms []model.Room
	err := r.db.Find(&rooms).Error
	return rooms, err
}

func (r *RoomRepository) GetAllWithAvailability(checkIn, checkOut time.Time) ([]model.Room, []int, error) {
	var rooms []model.Room
	if err := r.db.Find(&rooms).Error; err != nil {
		return nil, nil, err
	}

	availabilities := make([]int, len(rooms))
	for i, room := range rooms {
		available, err := r.CheckAvailability(room.ID, checkIn, checkOut)
		if err != nil {
			return nil, nil, err
		}
		availabilities[i] = available
	}

	return rooms, availabilities, nil
}

func (r *RoomRepository) GetByID(id uint) (*model.Room, error) {
	var room model.Room
	err := r.db.First(&room, id).Error
	return &room, err
}

func (r *RoomRepository) GetByIDWithLock(tx *gorm.DB, id uint) (*model.Room, error) {
	var room model.Room
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&room, id).Error
	return &room, err
}

func (r *RoomRepository) CheckAvailability(roomID uint, checkIn, checkOut time.Time) (int, error) {
	var room model.Room
	if err := r.db.First(&room, roomID).Error; err != nil {
		return 0, err
	}

	var totalBookedRooms int64
	err := r.db.Model(&model.Booking{}).
		Select("COALESCE(SUM(room_quantity), 0)").
		Where("room_id = ? AND status IN (?, ?)", roomID, model.BookingStatusPending, model.BookingStatusConfirmed).
		Where("(check_in_date < ? AND check_out_date > ?)", checkOut, checkIn).
		Scan(&totalBookedRooms).Error

	if err != nil {
		return 0, err
	}

	fmt.Println("totalBookedRooms", totalBookedRooms)
	available := room.TotalStock - int(totalBookedRooms)
	if available < 0 {
		available = 0
	}

	return available, nil
}

func (r *RoomRepository) Update(room *model.Room) error {
	return r.db.Model(&model.Room{}).Where("id = ?", room.ID).Updates(map[string]interface{}{
		"name":                 room.Name,
		"description":          room.Description,
		"capacity":             room.Capacity,
		"price_per_night":      room.PricePerNight,
		"price_with_breakfast": room.PriceWithBreakfast,
		"total_stock":          room.TotalStock,
	}).Error
}
