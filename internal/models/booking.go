package models

import (
	"time"

	"gorm.io/gorm"
)

type Booking struct {
	gorm.Model

	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID"`

	PropertyID uint
	Property   Property `gorm:"foreignKey:PropertyID"`

	Type        string
	Message     string
	ContactTime string
	EventDate   *time.Time
	GuestCount  *int
	Status      string
}
