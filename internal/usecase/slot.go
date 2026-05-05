package usecase

import (
	"context"
	"errors"
	"fmt"
	"room-booking/internal/domain"
	"room-booking/internal/infrastructure"
	"room-booking/internal/repository"
	"time"
)

type SlotUsecase interface {
	ListByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]*domain.Slot, error)
}

type slotUsecase struct {
	slotRepo repository.SlotRepository
	roomRepo repository.RoomRepository
}

func NewSlotUsecase(
	slotRepo repository.SlotRepository,
	roomRepo repository.RoomRepository,
) SlotUsecase {
	return &slotUsecase{
		slotRepo: slotRepo,
		roomRepo: roomRepo,
	}
}

func (uc *slotUsecase) ListByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]*domain.Slot, error) {
	_, err := uc.roomRepo.GetByID(ctx, roomID)
	if errors.Is(err, infrastructure.ErrNotFound) {
		return nil, ErrRoomNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("slotUsecase.ListByRoomAndDate get room: %w", err)
	}

	slots, err := uc.slotRepo.ListByRoomAndDate(ctx, roomID, date)
	if err != nil {
		return nil, fmt.Errorf("slotUsecase.ListByRoomAndDate: %w", err)
	}

	return slots, nil
}
