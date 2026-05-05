package repository

import (
	"context"
	"room-booking/internal/domain"
	"time"
)

type UserRepository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
}

type RoomRepository interface {
	List(ctx context.Context) ([]*domain.Room, error)
	GetByID(ctx context.Context, id string) (*domain.Room, error)
	Create(ctx context.Context, room *domain.Room) error
}

type ScheduleRepository interface {
	GetByRoomID(ctx context.Context, roomID string) (*domain.Schedule, error)
	Create(ctx context.Context, schedule *domain.Schedule) error
	ExistsByRoomID(ctx context.Context, roomID string) (bool, error)
}

type SlotRepository interface {
	ListByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]*domain.Slot, error)
	GetByID(ctx context.Context, id string) (*domain.Slot, error)
	BulkCreate(ctx context.Context, slot []*domain.Slot) error
	LockByID(ctx context.Context, id string) (*domain.Slot, error)
}

type BookingRepository interface {
	Create(ctx context.Context, booking *domain.Booking) error
	GetByID(ctx context.Context, id string) (*domain.Booking, error)
	Cancel(ctx context.Context, id string) (*domain.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) (*PaginatedBookings, error)
	ListFutureByUserID(ctx context.Context, userID string) ([]*domain.Booking, error)
	GetActiveBySlotID(ctx context.Context, slotID string) (*domain.Booking, error)
}
