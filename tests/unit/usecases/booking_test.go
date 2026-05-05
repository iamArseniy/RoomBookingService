package usecasespackage

import (
	"context"
	"room-booking/internal/repository"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"room-booking/internal/domain"
	"room-booking/internal/infrastructure"
	"room-booking/internal/mocks"
	"room-booking/internal/usecase"
)

func TestBookingCreate_Success(t *testing.T) {
	slotRepo := mocks.NewSlotRepository(t)
	bookingRepo := mocks.NewBookingRepository(t)
	txManager := mocks.NewTxManager(t)

	slot := &domain.Slot{
		ID:        "slot-1",
		StartTime: time.Now().Add(24 * time.Hour),
	}

	slotRepo.On("GetByID", mock.Anything, "slot-1").Return(slot, nil)
	txManager.On("WithTx", mock.Anything, mock.AnythingOfType("func(context.Context) error")).
		Run(func(args mock.Arguments) {
			fn := args.Get(1).(func(context.Context) error)
			fn(context.Background())
		}).Return(nil)
	slotRepo.On("LockByID", mock.Anything, "slot-1").Return(slot, nil)
	bookingRepo.On("GetActiveBySlotID", mock.Anything, "slot-1").Return(nil, nil)
	bookingRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	uc := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	booking, err := uc.Create(context.Background(), "user-1", "slot-1", false)

	assert.NoError(t, err)
	assert.Equal(t, "user-1", booking.UserID)
	assert.Equal(t, domain.Active, booking.Status)
}

func TestBookingCreate_SlotNotFound(t *testing.T) {
	slotRepo := mocks.NewSlotRepository(t)
	bookingRepo := mocks.NewBookingRepository(t)
	txManager := mocks.NewTxManager(t)

	slotRepo.On("GetByID", mock.Anything, "slot-x").Return(nil, infrastructure.ErrNotFound)

	uc := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	_, err := uc.Create(context.Background(), "user-1", "slot-x", false)

	assert.ErrorIs(t, err, usecase.ErrSlotNotFound)
}

func TestBookingCreate_SlotInPast(t *testing.T) {
	slotRepo := mocks.NewSlotRepository(t)
	bookingRepo := mocks.NewBookingRepository(t)
	txManager := mocks.NewTxManager(t)

	slot := &domain.Slot{
		ID:        "slot-old",
		StartTime: time.Now().Add(-1 * time.Hour),
	}
	slotRepo.On("GetByID", mock.Anything, "slot-old").Return(slot, nil)

	uc := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	_, err := uc.Create(context.Background(), "user-1", "slot-old", false)

	assert.ErrorIs(t, err, usecase.ErrSlotInPast)
}

func TestBookingCreate_AlreadyBooked(t *testing.T) {
	slotRepo := mocks.NewSlotRepository(t)
	bookingRepo := mocks.NewBookingRepository(t)
	txManager := mocks.NewTxManager(t)

	slot := &domain.Slot{ID: "slot-1", StartTime: time.Now().Add(time.Hour)}
	existing := &domain.Booking{ID: "existing-booking"}

	slotRepo.On("GetByID", mock.Anything, "slot-1").Return(slot, nil)
	txManager.On("WithTx", mock.Anything, mock.AnythingOfType("func(context.Context) error")).
		Run(func(args mock.Arguments) {
			fn := args.Get(1).(func(context.Context) error)
			fn(context.Background())
		}).Return(usecase.ErrSlotAlreadyBooked)
	slotRepo.On("LockByID", mock.Anything, "slot-1").Return(slot, nil)
	bookingRepo.On("GetActiveBySlotID", mock.Anything, "slot-1").Return(existing, nil)

	uc := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	_, err := uc.Create(context.Background(), "user-1", "slot-1", false)

	assert.Error(t, err)
}

func TestBookingCancel_Success(t *testing.T) {
	bookingRepo := mocks.NewBookingRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	booking := &domain.Booking{ID: "b-1", UserID: "user-1", Status: domain.Active}
	cancelled := &domain.Booking{ID: "b-1", UserID: "user-1", Status: domain.Cancelled}

	bookingRepo.On("GetByID", mock.Anything, "b-1").Return(booking, nil)
	bookingRepo.On("Cancel", mock.Anything, "b-1").Return(cancelled, nil)

	uc := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	result, err := uc.Cancel(context.Background(), "user-1", "b-1")

	assert.NoError(t, err)
	assert.Equal(t, domain.Cancelled, result.Status)
}

func TestBookingCancel_NotYours(t *testing.T) {
	bookingRepo := mocks.NewBookingRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	booking := &domain.Booking{ID: "b-1", UserID: "user-1", Status: domain.Active}
	bookingRepo.On("GetByID", mock.Anything, "b-1").Return(booking, nil)

	uc := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	_, err := uc.Cancel(context.Background(), "another-user", "b-1")

	assert.ErrorIs(t, err, usecase.ErrNotYourBooking)
}

func TestBookingListAll_Pagination(t *testing.T) {
	bookingRepo := mocks.NewBookingRepository(t)
	slotRepo := mocks.NewSlotRepository(t)
	txManager := mocks.NewTxManager(t)

	expected := &repository.PaginatedBookings{Items: []*domain.Booking{}, Total: 0}
	bookingRepo.On("ListAll", mock.Anything, 1, 20).Return(expected, nil)

	uc := usecase.NewBookingUsecase(bookingRepo, slotRepo, txManager)
	result, err := uc.ListAll(context.Background(), 0, 0)

	assert.NoError(t, err)
	assert.NotNil(t, result)
}
