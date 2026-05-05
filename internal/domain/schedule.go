package domain

type Schedule struct {
	ID         string
	RoomID     string
	StartTime  string
	EndTime    string
	DaysOfWeek []int
}
