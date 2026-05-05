package usecase

import (
	"context"
	"errors"
	"fmt"
	"room-booking/internal/domain"
	"room-booking/internal/infrastructure"
	"room-booking/internal/repository"
	"time"

	"github.com/google/uuid"
)

type ScheduleUsecase interface {
	Create(ctx context.Context, roomID string, startTime, endTime string, daysOfWeek []int) (*domain.Schedule, error)
	GetByRoomID(ctx context.Context, roomID string) (*domain.Schedule, error)
}

type scheduleUsecase struct {
	scheduleRepo repository.ScheduleRepository
	roomRepo     repository.RoomRepository
	slotRepo     repository.SlotRepository
	txManager    repository.TxManager
}

func (uc *scheduleUsecase) Create(ctx context.Context, roomID string, startTime, endTime string, daysOfWeek []int) (*domain.Schedule, error) {
	for _, d := range daysOfWeek {
		if d < 1 || d > 7 {
			return nil, ErrInvalidDaysOfWeek
		}
	}

	_, err := uc.roomRepo.GetByID(ctx, roomID)
	if errors.Is(err, infrastructure.ErrNotFound) {
		return nil, ErrRoomNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scheduleUsecase.Create: %w", err)
	}

	schedule := &domain.Schedule{
		ID:         uuid.New().String(),
		RoomID:     roomID,
		StartTime:  startTime,
		EndTime:    endTime,
		DaysOfWeek: daysOfWeek,
	}
	slots, err := generateSlots(schedule, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("scheduleUsecase.Create generateSlots: %w", err)
	}

	err = uc.txManager.WithTx(ctx, func(ctx context.Context) error {
		exists, err := uc.scheduleRepo.ExistsByRoomID(ctx, roomID)
		if err != nil {
			return fmt.Errorf("check schedule exists: %w", err)
		}
		if exists {
			return ErrScheduleExists
		}

		if err := uc.scheduleRepo.Create(ctx, schedule); err != nil {
			return fmt.Errorf("create schedule: %w", err)
		}
		if err := uc.slotRepo.BulkCreate(ctx, slots); err != nil {
			return fmt.Errorf("bulk create slots: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scheduleUsecase.Create tx: %w", err)
	}
	return schedule, nil
}

func (uc *scheduleUsecase) GetByRoomID(ctx context.Context, roomID string) (*domain.Schedule, error) {
	schedule, err := uc.scheduleRepo.GetByRoomID(ctx, roomID)
	if errors.Is(err, infrastructure.ErrNotFound) {
		return nil, ErrScheduleNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scheduleUsecase.GetByRoomID %w", err)
	}
	return schedule, nil
}

func NewScheduleUsecase(
	scheduleRepo repository.ScheduleRepository,
	roomRepo repository.RoomRepository,
	slotRepo repository.SlotRepository,
	txManager repository.TxManager,
) ScheduleUsecase {
	return &scheduleUsecase{
		scheduleRepo: scheduleRepo,
		roomRepo:     roomRepo,
		slotRepo:     slotRepo,
		txManager:    txManager,
	}
}
