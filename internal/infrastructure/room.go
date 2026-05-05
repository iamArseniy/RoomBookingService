package infrastructure

import (
	"context"
	"fmt"
	"room-booking/internal/domain"
	"room-booking/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type roomRepo struct {
	pool *pgxpool.Pool
}

func NewRoomRepository(pool *pgxpool.Pool) repository.RoomRepository {
	return &roomRepo{pool: pool}
}
func (r *roomRepo) db(ctx context.Context) repository.DBExecutor {
	return extractExecutor(ctx, r.pool)
}

func (r *roomRepo) List(ctx context.Context) ([]*domain.Room, error) {
	rows, err := r.db(ctx).Query(ctx,
		`SELECT  id, name, description, capacity, created_at
		 FROM rooms
		 ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("roomRepo.List: %w", mapPgError(err))
	}
	defer rows.Close()

	var rooms []*domain.Room
	for rows.Next() {
		room, err := scanRoom(rows)
		if err != nil {
			return nil, fmt.Errorf("roomRepo.List scan: %w", err)
		}
		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("roomRepo.List rows: %w", mapPgError(err))
	}
	return rooms, nil
}

func (r *roomRepo) GetByID(ctx context.Context, id string) (*domain.Room, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, name, description, capacity, created_at
		 FROM rooms
		 WHERE id = $1`,
		id,
	)
	room, err := scanRoom(row)
	if err != nil {
		return nil, fmt.Errorf("roomRepo.GetByID (id=%s): %w", id, err)
	}
	return room, nil
}

func (r *roomRepo) Create(ctx context.Context, room *domain.Room) error {
	_, err := r.db(ctx).Exec(ctx,
		`INSERT INTO rooms (id,name, description, capacity, created_at) VALUES ($1,$2,$3,$4, $5)`,
		room.ID, room.Name, room.Description, room.Capacity, room.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("roomRepo.Create: %w", mapPgError(err))
	}
	return nil
}

func scanRoom(row pgx.Row) (*domain.Room, error) {
	r := &domain.Room{}
	err := row.Scan(
		&r.ID,
		&r.Name,
		&r.Description,
		&r.Capacity,
		&r.CreatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return r, nil
}
