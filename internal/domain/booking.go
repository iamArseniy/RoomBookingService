package domain

import "time"

type BookingStatus string

const (
	Active    BookingStatus = "active"
	Cancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID             string
	UserID         string
	SlotID         string
	Status         BookingStatus
	CreatedAt      time.Time
	ConferenceLink *string
}
