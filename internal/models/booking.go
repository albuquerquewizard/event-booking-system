package models

import "gorm.io/gorm"

type Booking struct {
	gorm.Model
	UserID     uint
	EventID    uint
	Quantity   int
	TotalPrice float64

	User  User  `gorm:"foreignKey:UserID"`
	Event Event `gorm:"foreignKey:EventID"`
}
