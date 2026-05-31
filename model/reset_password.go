package model

import (
	"time"

	"gorm.io/gorm"
)

type PasswordResetToken struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID    uint       `gorm:"not null;index"`
	TokenHash string     `gorm:"not null;uniqueIndex"` // sha256(token)
	ExpiresAt time.Time  `gorm:"not null;index"`
	UsedAt    *time.Time `gorm:"index"`

	// optional: request metadata
	RequestedIP string `gorm:"type:varchar(64)"`
	UserAgent   string `gorm:"type:text"`
}
