package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"room-booking/internal/domain"
	"room-booking/internal/repository"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type bookingRepo struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(pool *pgxpool.Pool) repository.BookingRepository {
	return &bookingRepo{pool: pool}
}

func (r *bookingRepo) db(ctx context.Context) repository.DBExecutor {
	return extractExecutor(ctx, r.pool)
}

func (r *bookingRepo) Create(ctx context.Context, b *domain.Booking) error {
	_, err := r.db(ctx).Exec(ctx,
		`INSERT INTO bookings (id, user_id, slot_id, status, conference_link, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		b.ID, b.UserID, b.SlotID, b.Status, b.ConferenceLink, b.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("bookingRepo.Create: %w", mapPgError(err))
	}
	return nil
}

func (r *bookingRepo) GetByID(ctx context.Context, id string) (*domain.Booking, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, user_id, slot_id, status, conference_link, created_at
		 FROM bookings
		 WHERE id = $1`,
		id,
	)
	b, err := scanBooking(row)
	if err != nil {
		return nil, fmt.Errorf("bookingRepo.GetByID (id=%s): %w", id, err)
	}
	return b, nil
}

func (r *bookingRepo) Cancel(ctx context.Context, id string) (*domain.Booking, error) {
	row := r.db(ctx).QueryRow(ctx,
		`UPDATE bookings
		 SET status = 'cancelled'
		 WHERE id = $1 AND status = 'active'
		 RETURNING id, user_id, slot_id, status, conference_link, created_at`,
		id,
	)
	b, err := scanBooking(row)
	if err != nil {
		return nil, fmt.Errorf("bookingRepo.Cancel (id=%s): %w", id, err)
	}
	if b == nil {
		return r.GetByID(ctx, id)
	}
	return b, nil
}

func (r *bookingRepo) ListAll(ctx context.Context, page, pageSize int) (*repository.PaginatedBookings, error) {
	offset := (page - 1) * pageSize

	rows, err := r.db(ctx).Query(ctx,
		`SELECT id, user_id, slot_id, status, conference_link, created_at,
		        COUNT(*) OVER() AS total
		 FROM bookings
		 ORDER BY created_at DESC
		 LIMIT  $1
		 OFFSET $2`,
		pageSize, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("bookingRepo.ListAll: %w", mapPgError(err))
	}
	defer rows.Close()

	var (
		bookings []*domain.Booking
		total    int
	)
	for rows.Next() {
		b := &domain.Booking{}
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.SlotID,
			&b.Status, &b.ConferenceLink, &b.CreatedAt,
			&total,
		); err != nil {
			return nil, fmt.Errorf("bookingRepo.ListAll scan: %w", mapPgError(err))
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bookingRepo.ListAll rows: %w", mapPgError(err))
	}

	return &repository.PaginatedBookings{
		Items:    bookings,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (r *bookingRepo) ListFutureByUserID(ctx context.Context, userID string) ([]*domain.Booking, error) {
	rows, err := r.db(ctx).Query(ctx,
		`SELECT b.id, b.user_id, b.slot_id, b.status, b.conference_link, b.created_at
		 FROM bookings b
		 JOIN slots s ON s.id = b.slot_id
		 WHERE b.user_id = $1
		   AND s.start_time > $2
		   AND b.status = 'active'
		 ORDER BY s.start_time`,
		userID, time.Now().UTC(),
	)
	if err != nil {
		return nil, fmt.Errorf("bookingRepo.ListFutureByUserID (userID=%s): %w", userID, mapPgError(err))
	}
	defer rows.Close()

	var result []*domain.Booking
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("bookingRepo.ListFutureByUserID scan: %w", err)
		}
		result = append(result, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bookingRepo.ListFutureByUserID rows: %w", mapPgError(err))
	}

	return result, nil
}

func (r *bookingRepo) GetActiveBySlotID(ctx context.Context, slotID string) (*domain.Booking, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, user_id, slot_id, status, conference_link, created_at
		 FROM bookings
		 WHERE slot_id = $1
		   AND status  = 'active'`,
		slotID,
	)
	b, err := scanBooking(row)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("bookingRepo.GetActiveBySlotID (slotID=%s): %w", slotID, err)
	}
	return b, nil
}

func scanBooking(row pgx.Row) (*domain.Booking, error) {
	b := &domain.Booking{}
	err := row.Scan(
		&b.ID,
		&b.UserID,
		&b.SlotID,
		&b.Status,
		&b.ConferenceLink,
		&b.CreatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return b, nil
}
