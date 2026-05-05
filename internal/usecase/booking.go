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

type BookingUsecase interface {
	Create(ctx context.Context, userID, slotID string, createConferenceLink bool) (*domain.Booking, error)
	Cancel(ctx context.Context, userID, bookingID string) (*domain.Booking, error)
	ListMy(ctx context.Context, userID string) ([]*domain.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) (*repository.PaginatedBookings, error)
}

type bookingUsecase struct {
	bookingRepo repository.BookingRepository
	slotRepo    repository.SlotRepository
	txManager   repository.TxManager
}

func NewBookingUsecase(
	bookingRepo repository.BookingRepository,
	slotRepo repository.SlotRepository,
	txManager repository.TxManager,
) BookingUsecase {
	return &bookingUsecase{
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
		txManager:   txManager,
	}
}

func (uc *bookingUsecase) Create(ctx context.Context, userID, slotID string, createConferenceLink bool) (*domain.Booking, error) {
	slot, err := uc.slotRepo.GetByID(ctx, slotID)
	if errors.Is(err, infrastructure.ErrNotFound) {
		return nil, ErrSlotNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("bookingUsecase.Create get slot: %w", err)
	}
	if slot.StartTime.Before(time.Now().UTC()) {
		return nil, ErrSlotInPast
	}
	var conferenceLink *string
	if createConferenceLink {
		link := generateConferenceLink()
		conferenceLink = &link
	}
	booking := &domain.Booking{
		ID:             uuid.New().String(),
		UserID:         userID,
		SlotID:         slotID,
		Status:         domain.Active,
		ConferenceLink: conferenceLink,
		CreatedAt:      time.Now().UTC(),
	}
	err = uc.txManager.WithTx(ctx, func(ctx context.Context) error {
		_, err := uc.slotRepo.LockByID(ctx, slotID)
		if err != nil {
			return fmt.Errorf("lock slot: %w", err)
		}

		existing, err := uc.bookingRepo.GetActiveBySlotID(ctx, slotID)
		if err != nil {
			return fmt.Errorf("check slot: %w", err)
		}
		if existing != nil {
			return ErrSlotAlreadyBooked
		}

		if err := uc.bookingRepo.Create(ctx, booking); err != nil {
			return fmt.Errorf("create booking: %w", err)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("bookingUsecase.Create tx: %w", err)
	}

	return booking, nil
}
func (uc *bookingUsecase) Cancel(ctx context.Context, userID, bookingID string) (*domain.Booking, error) {
	booking, err := uc.bookingRepo.GetByID(ctx, bookingID)
	if errors.Is(err, infrastructure.ErrNotFound) {
		return nil, ErrBookingNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("bookingUsecase.Cancel get: %w", err)
	}
	if booking.UserID != userID {
		return nil, ErrNotYourBooking
	}

	if booking.Status == domain.Cancelled {
		return booking, nil
	}

	booking, err = uc.bookingRepo.Cancel(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("bookingUsecase.Cancel: %w", err)
	}

	return booking, nil
}

func (uc *bookingUsecase) ListMy(ctx context.Context, userID string) ([]*domain.Booking, error) {
	bookings, err := uc.bookingRepo.ListFutureByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("bookingUsecase.ListMy: %w", err)
	}
	return bookings, nil
}

func (uc *bookingUsecase) ListAll(ctx context.Context, page, pageSize int) (*repository.PaginatedBookings, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	result, err := uc.bookingRepo.ListAll(ctx, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("bookingUsecase.ListAll: %w", err)
	}
	return result, nil
}

func generateConferenceLink() string {
	return fmt.Sprintf("https://example.com/%s", uuid.New().String())
}
