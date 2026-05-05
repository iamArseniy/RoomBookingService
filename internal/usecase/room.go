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

type RoomUsecase interface {
	Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error)
	GetByID(ctx context.Context, id string) (*domain.Room, error)
	List(ctx context.Context) ([]*domain.Room, error)
}

type roomUsecase struct {
	roomRepo repository.RoomRepository
}

func NewRoomUsecase(roomRepo repository.RoomRepository) RoomUsecase {
	return &roomUsecase{roomRepo: roomRepo}
}

func (uc *roomUsecase) Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error) {
	room := &domain.Room{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   time.Now().UTC(),
	}

	if err := uc.roomRepo.Create(ctx, room); err != nil {
		return nil, fmt.Errorf("roomUsecase.Create: %w", err)
	}
	return room, nil
}

func (uc *roomUsecase) GetByID(ctx context.Context, id string) (*domain.Room, error) {
	room, err := uc.roomRepo.GetByID(ctx, id)
	if errors.Is(err, infrastructure.ErrNotFound) {
		return nil, ErrRoomNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("roomUsecase.GetByID: %w", err)
	}
	return room, nil
}
func (uc *roomUsecase) List(ctx context.Context) ([]*domain.Room, error) {
	rooms, err := uc.roomRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("roomUsecase.List: %w", err)
	}
	return rooms, nil
}
