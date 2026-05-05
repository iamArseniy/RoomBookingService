package infrastructure

import (
	"context"
	"fmt"
	"room-booking/internal/domain"
	"room-booking/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type scheduleRepo struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) repository.ScheduleRepository {
	return &scheduleRepo{pool: pool}
}
func (r *scheduleRepo) db(ctx context.Context) repository.DBExecutor {
	return extractExecutor(ctx, r.pool)
}

func (r *scheduleRepo) ExistsByRoomID(ctx context.Context, roomID string) (bool, error) {
	var exists bool
	err := r.db(ctx).QueryRow(ctx,
		`SELECT EXISTS(
		     SELECT 1 FROM schedules WHERE room_id = $1
		 )`,
		roomID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("scheduleRepo.ExistsByRoomID (roomID=%s): %w", roomID, mapPgError(err))
	}
	return exists, nil
}

func (r *scheduleRepo) GetByRoomID(ctx context.Context, roomID string) (*domain.Schedule, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, room_id,
		        to_char(start_time, 'HH24:MI'),
		        to_char(end_time,   'HH24:MI'),
		        days_of_week
		 FROM schedules
		 WHERE room_id = $1`,
		roomID,
	)
	s, err := scanSchedule(row)
	if err != nil {
		return nil, fmt.Errorf("scheduleRepo.GetByRoomID (roomID=%s): %w", roomID, err)
	}
	return s, nil
}

func (r *scheduleRepo) Create(ctx context.Context, s *domain.Schedule) error {
	_, err := r.db(ctx).Exec(ctx,
		`INSERT INTO schedules (id, room_id, start_time, end_time, days_of_week)
		 VALUES ($1, $2, $3::time, $4::time, $5)`,
		s.ID, s.RoomID, s.StartTime, s.EndTime, s.DaysOfWeek,
	)
	if err != nil {
		return fmt.Errorf("scheduleRepo.Create (roomID=%s): %w", s.RoomID, mapPgError(err))
	}
	return nil
}

func scanSchedule(row pgx.Row) (*domain.Schedule, error) {
	s := &domain.Schedule{}
	err := row.Scan(
		&s.ID,
		&s.RoomID,
		&s.StartTime,
		&s.EndTime,
		&s.DaysOfWeek,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return s, nil
}
