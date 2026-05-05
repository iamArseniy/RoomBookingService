package usecasespackage

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"room-booking/internal/domain"
	"room-booking/internal/infrastructure"
	"room-booking/internal/mocks"
	"room-booking/internal/usecase"
)

func TestScheduleCreate_Success(t *testing.T) {
	scheduleRepo := mocks.NewScheduleRepository(t)
	roomRepo := mocks.NewRoomRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	roomRepo.On("GetByID", mock.Anything, "room-1").Return(&domain.Room{ID: "room-1"}, nil)
	txManager.On("WithTx", mock.Anything, mock.AnythingOfType("func(context.Context) error")).
		Run(func(args mock.Arguments) {
			fn := args.Get(1).(func(context.Context) error)
			fn(context.Background())
		}).Return(nil)
	scheduleRepo.On("ExistsByRoomID", mock.Anything, "room-1").Return(false, nil)
	scheduleRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	slotRepo.On("BulkCreate", mock.Anything, mock.Anything).Return(nil)

	uc := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	schedule, err := uc.Create(context.Background(), "room-1", "09:00", "18:00", []int{1, 2, 3, 4, 5})

	assert.NoError(t, err)
	assert.Equal(t, "room-1", schedule.RoomID)
	assert.Equal(t, "09:00", schedule.StartTime)
}

func TestScheduleCreate_RoomNotFound(t *testing.T) {
	scheduleRepo := mocks.NewScheduleRepository(t)
	roomRepo := mocks.NewRoomRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	roomRepo.On("GetByID", mock.Anything, "room-x").Return(nil, infrastructure.ErrNotFound)

	uc := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	_, err := uc.Create(context.Background(), "room-x", "09:00", "18:00", []int{1})

	assert.ErrorIs(t, err, usecase.ErrRoomNotFound)
}

func TestScheduleCreate_InvalidDays(t *testing.T) {
	scheduleRepo := mocks.NewScheduleRepository(t)
	roomRepo := mocks.NewRoomRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	uc := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	_, err := uc.Create(context.Background(), "room-1", "09:00", "18:00", []int{0, 8})

	assert.ErrorIs(t, err, usecase.ErrInvalidDaysOfWeek)
}

func TestScheduleCreate_AlreadyExists(t *testing.T) {
	scheduleRepo := mocks.NewScheduleRepository(t)
	roomRepo := mocks.NewRoomRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	roomRepo.On("GetByID", mock.Anything, "room-1").Return(&domain.Room{ID: "room-1"}, nil)
	txManager.On("WithTx", mock.Anything, mock.AnythingOfType("func(context.Context) error")).
		Run(func(args mock.Arguments) {
			fn := args.Get(1).(func(context.Context) error)
			fn(context.Background())
		}).Return(usecase.ErrScheduleExists)
	scheduleRepo.On("ExistsByRoomID", mock.Anything, "room-1").Return(true, nil)

	uc := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	_, err := uc.Create(context.Background(), "room-1", "09:00", "18:00", []int{1})

	assert.Error(t, err)
}

func TestScheduleGetByRoomID_Success(t *testing.T) {
	scheduleRepo := mocks.NewScheduleRepository(t)
	roomRepo := mocks.NewRoomRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	expected := &domain.Schedule{ID: "s-1", RoomID: "room-1"}
	scheduleRepo.On("GetByRoomID", mock.Anything, "room-1").Return(expected, nil)

	uc := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	result, err := uc.GetByRoomID(context.Background(), "room-1")

	assert.NoError(t, err)
	assert.Equal(t, "s-1", result.ID)
}

func TestScheduleGetByRoomID_NotFound(t *testing.T) {
	scheduleRepo := mocks.NewScheduleRepository(t)
	roomRepo := mocks.NewRoomRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	scheduleRepo.On("GetByRoomID", mock.Anything, "room-x").Return(nil, infrastructure.ErrNotFound)

	uc := usecase.NewScheduleUsecase(scheduleRepo, roomRepo, slotRepo, txManager)
	_, err := uc.GetByRoomID(context.Background(), "room-x")

	assert.ErrorIs(t, err, usecase.ErrScheduleNotFound)
}
