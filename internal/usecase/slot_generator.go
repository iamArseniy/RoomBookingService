package usecase

import (
	"room-booking/internal/domain"
	"time"

	"github.com/google/uuid"
)

const (
	slotDuration = time.Minute * 30
	slotDays     = 30
)

func generateSlots(schedule *domain.Schedule, from time.Time) ([]*domain.Slot, error) {
	startTime, err := time.Parse("15:04", schedule.StartTime)
	if err != nil {
		return nil, err
	}
	endTime, err := time.Parse("15:04", schedule.EndTime)
	if err != nil {
		return nil, err
	}
	allowedDays := make(map[int]struct{}, len(schedule.DaysOfWeek))
	for _, d := range schedule.DaysOfWeek {
		allowedDays[d] = struct{}{}
	}

	horizon := from.Add(slotDays * time.Hour * 24)
	var slots []*domain.Slot

	for day := from; day.Before(horizon); day = day.AddDate(0, 0, 1) {
		wd := int(day.Weekday())
		if wd == 0 {
			wd = 7
		}
		if _, ok := allowedDays[wd]; !ok {
			continue
		}
		slotStart := time.Date(
			day.Year(), day.Month(), day.Day(),
			startTime.Hour(), startTime.Minute(), 0, 0, time.UTC,
		)
		dayEnd := time.Date(
			day.Year(), day.Month(), day.Day(),
			endTime.Hour(), endTime.Minute(), 0, 0, time.UTC,
		)
		for !slotStart.Add(slotDuration).After(dayEnd) {
			slotEnd := slotStart.Add(slotDuration)
			slots = append(slots, &domain.Slot{
				ID:        uuid.New().String(),
				RoomID:    schedule.RoomID,
				StartTime: slotStart,
				EndTime:   slotEnd,
			})
			slotStart = slotEnd
		}
	}
	return slots, nil
}
