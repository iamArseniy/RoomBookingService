package usecasespackage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"room-booking/internal/domain"
	"room-booking/internal/infrastructure"
	"room-booking/internal/mocks"
	"room-booking/internal/usecase"
)

func TestSlotListByRoomAndDate_Success(t *testing.T) {
	slotRepo := mocks.NewSlotRepository(t)
	roomRepo := mocks.NewRoomRepository(t)

	date := time.Now()
	slots := []*domain.Slot{
		{ID: "slot-1", RoomID: "room-1"},
		{ID: "slot-2", RoomID: "room-1"},
	}
	roomRepo.On("GetByID", mock.Anything, "room-1").Return(&domain.Room{ID: "room-1"}, nil)
	slotRepo.On("ListByRoomAndDate", mock.Anything, "room-1", date).Return(slots, nil)

	uc := usecase.NewSlotUsecase(slotRepo, roomRepo)
	result, err := uc.ListByRoomAndDate(context.Background(), "room-1", date)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestSlotListByRoomAndDate_RoomNotFound(t *testing.T) {
	slotRepo := mocks.NewSlotRepository(t)
	roomRepo := mocks.NewRoomRepository(t)

	roomRepo.On("GetByID", mock.Anything, "room-x").Return(nil, infrastructure.ErrNotFound)

	uc := usecase.NewSlotUsecase(slotRepo, roomRepo)
	_, err := uc.ListByRoomAndDate(context.Background(), "room-x", time.Now())

	assert.ErrorIs(t, err, usecase.ErrRoomNotFound)
}

func TestSlotListByRoomAndDate_Empty(t *testing.T) {
	slotRepo := mocks.NewSlotRepository(t)
	roomRepo := mocks.NewRoomRepository(t)

	date := time.Now()
	roomRepo.On("GetByID", mock.Anything, "room-1").Return(&domain.Room{ID: "room-1"}, nil)
	slotRepo.On("ListByRoomAndDate", mock.Anything, "room-1", date).Return([]*domain.Slot{}, nil)

	uc := usecase.NewSlotUsecase(slotRepo, roomRepo)
	result, err := uc.ListByRoomAndDate(context.Background(), "room-1", date)

	assert.NoError(t, err)
	assert.Empty(t, result)
}
