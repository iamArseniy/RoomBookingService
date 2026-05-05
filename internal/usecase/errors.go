package usecase

import "errors"

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")

	ErrRoomNotFound = errors.New("room not found")

	ErrScheduleNotFound  = errors.New("schedule not found")
	ErrScheduleExists    = errors.New("schedule already exists for this room")
	ErrInvalidDaysOfWeek = errors.New("daysOfWeek values must be between 1 and 7")

	ErrSlotNotFound = errors.New("slot not found")

	ErrBookingNotFound   = errors.New("booking not found")
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrSlotInPast        = errors.New("slot is in the past")
	ErrNotYourBooking    = errors.New("booking does not belong to the user")
)
