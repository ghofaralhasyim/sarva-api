package model

import (
	"time"

	"gorm.io/gorm"
)

type Room struct {
	ID                 uint           `gorm:"primarykey" json:"id"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`
	Name               string         `gorm:"not null" json:"name"`
	Description        string         `json:"description"`
	Capacity           int            `gorm:"not null" json:"capacity"`
	PricePerNight      float64        `gorm:"not null" json:"price_per_night"`
	PriceWithBreakfast float64        `gorm:"not null" json:"price_with_breakfast"`
	TotalStock         int            `gorm:"not null" json:"total_stock"`
	ImageURL           string         `json:"image_url"`
}

// RoomWithAvailability is a response model that includes availability info
type RoomWithAvailability struct {
	Room
	AvailableRooms int  `json:"available_rooms"`
	IsAvailable    bool `json:"is_available"`
}
