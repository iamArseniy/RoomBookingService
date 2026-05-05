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

type slotRepo struct {
	pool *pgxpool.Pool
}

func NewSlotRepository(pool *pgxpool.Pool) repository.SlotRepository {
	return &slotRepo{pool: pool}
}
func (r *slotRepo) db(ctx context.Context) repository.DBExecutor {
	return extractExecutor(ctx, r.pool)
}

func (r *slotRepo) ListByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]*domain.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	rows, err := r.db(ctx).Query(ctx,
		`SELECT id, room_id, start_time, end_time
		 FROM slots
		 WHERE room_id  = $1
		   AND start_time >= $2
		   AND start_time <  $3
		 ORDER BY start_time`,
		roomID, dayStart, dayEnd,
	)
	if err != nil {
		return nil, fmt.Errorf("slotRepo.ListByRoomAndDate (roomID=%s, date=%s): %w",
			roomID, date.Format(time.DateOnly), mapPgError(err))
	}
	defer rows.Close()

	var result []*domain.Slot
	for rows.Next() {
		s, err := scanSlot(rows)
		if err != nil {
			return nil, fmt.Errorf("slotRepo.ListByRoomAndDate scan: %w", err)
		}
		result = append(result, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("slotRepo.ListByRoomAndDate rows: %w", mapPgError(err))
	}

	return result, nil
}

func (r *slotRepo) GetByID(ctx context.Context, id string) (*domain.Slot, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, room_id, start_time, end_time
		 FROM slots
		 WHERE id = $1`,
		id,
	)
	s, err := scanSlot(row)
	if err != nil {
		return nil, fmt.Errorf("slotRepo.GetByID (id=%s): %w", id, err)
	}
	return s, nil
}

func (r *slotRepo) BulkCreate(ctx context.Context, slots []*domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	ids := make([]string, len(slots))
	roomIDs := make([]string, len(slots))
	startTimes := make([]time.Time, len(slots))
	endTimes := make([]time.Time, len(slots))

	for i, s := range slots {
		ids[i] = s.ID
		roomIDs[i] = s.RoomID
		startTimes[i] = s.StartTime
		endTimes[i] = s.EndTime
	}

	_, err := r.db(ctx).Exec(ctx,
		`INSERT INTO slots (id, room_id, start_time, end_time)
		 SELECT * FROM UNNEST(
		     $1::uuid[],
		     $2::uuid[],
		     $3::timestamptz[],
		     $4::timestamptz[]
		 )
		 ON CONFLICT (room_id, start_time) DO NOTHING`,
		ids, roomIDs, startTimes, endTimes,
	)
	if err != nil {
		return fmt.Errorf("slotRepo.BulkCreate: %w", mapPgError(err))
	}
	return nil
}

func scanSlot(row pgx.Row) (*domain.Slot, error) {
	s := &domain.Slot{}
	err := row.Scan(
		&s.ID,
		&s.RoomID,
		&s.StartTime,
		&s.EndTime,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return s, nil
}

func (r *slotRepo) LockByID(ctx context.Context, id string) (*domain.Slot, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, room_id, start_time, end_time
         FROM slots
         WHERE id = $1
         FOR UPDATE`,
		id,
	)
	s, err := scanSlot(row)
	if errors.Is(err, ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("slotRepo.LockByID: %w", err)
	}
	return s, nil
}
