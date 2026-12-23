package models

import (
	"gorm.io/gorm"
)

type Booking struct {
	gorm.Model

	UserID uint `gorm:"not null;index"`
	User   User `gorm:"foreignKey:UserID"`

	PropertyID uint
	Properties []Property `gorm:"foreignKey:PropertyID"`

	Status string
}
