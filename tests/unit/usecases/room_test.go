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

func TestRoomCreate_Success(t *testing.T) {
	roomRepo := mocks.NewRoomRepository(t)
	roomRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	desc := "Main room"
	cap := 10
	uc := usecase.NewRoomUsecase(roomRepo)
	room, err := uc.Create(context.Background(), "Room A", &desc, &cap)

	assert.NoError(t, err)
	assert.Equal(t, "Room A", room.Name)
	assert.Equal(t, &desc, room.Description)
	assert.Equal(t, &cap, room.Capacity)
	assert.NotEmpty(t, room.ID)
}

func TestRoomCreate_NoOptionalFields(t *testing.T) {
	roomRepo := mocks.NewRoomRepository(t)
	roomRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	uc := usecase.NewRoomUsecase(roomRepo)
	room, err := uc.Create(context.Background(), "Room B", nil, nil)

	assert.NoError(t, err)
	assert.Equal(t, "Room B", room.Name)
	assert.Nil(t, room.Description)
	assert.Nil(t, room.Capacity)
}

func TestRoomGetByID_Success(t *testing.T) {
	roomRepo := mocks.NewRoomRepository(t)
	expected := &domain.Room{ID: "room-1", Name: "Room A"}
	roomRepo.On("GetByID", mock.Anything, "room-1").Return(expected, nil)

	uc := usecase.NewRoomUsecase(roomRepo)
	room, err := uc.GetByID(context.Background(), "room-1")

	assert.NoError(t, err)
	assert.Equal(t, "room-1", room.ID)
}

func TestRoomGetByID_NotFound(t *testing.T) {
	roomRepo := mocks.NewRoomRepository(t)
	roomRepo.On("GetByID", mock.Anything, "room-x").Return(nil, infrastructure.ErrNotFound)

	uc := usecase.NewRoomUsecase(roomRepo)
	_, err := uc.GetByID(context.Background(), "room-x")

	assert.ErrorIs(t, err, usecase.ErrRoomNotFound)
}

func TestRoomList_Success(t *testing.T) {
	roomRepo := mocks.NewRoomRepository(t)
	rooms := []*domain.Room{
		{ID: "room-1", Name: "Room A"},
		{ID: "room-2", Name: "Room B"},
	}
	roomRepo.On("List", mock.Anything).Return(rooms, nil)

	uc := usecase.NewRoomUsecase(roomRepo)
	result, err := uc.List(context.Background())

	assert.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestRoomList_Empty(t *testing.T) {
	roomRepo := mocks.NewRoomRepository(t)
	roomRepo.On("List", mock.Anything).Return([]*domain.Room{}, nil)

	uc := usecase.NewRoomUsecase(roomRepo)
	result, err := uc.List(context.Background())

	assert.NoError(t, err)
	assert.Empty(t, result)
}
