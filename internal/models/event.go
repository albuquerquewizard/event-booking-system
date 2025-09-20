package models

import (
	"time"

	"gorm.io/gorm"
)

type Event struct {
	gorm.Model
	Title          string `gorm:"not null"`
	Description    string
	Venue          string
	Address        string
	City           string
	Date           time.Time
	Time           time.Time
	Price          float64
	TotalSeats     int
	AvailableSeats int
	OrganizerID    uint
	Organizer      User `gorm:"foreignKey:OrganizerID"`
}

type EventAttendee struct {
	gorm.Model
	EventID uint
	UserID  uint
}
