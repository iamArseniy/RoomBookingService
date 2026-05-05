package infrastructure

import (
	"context"
	"fmt"
	"room-booking/internal/domain"
	"room-booking/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) repository.UserRepository {
	return &userRepo{pool: pool}
}
func (r *userRepo) db(ctx context.Context) repository.DBExecutor {
	return extractExecutor(ctx, r.pool)
}

func (r *userRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, email, password_hash, role, created_at
				FROM users
				WHERE id = $1`,
		id,
	)
	u, err := scanUser(row)
	if err != nil {
		return nil, fmt.Errorf("userRepo.GetByID (id=%s): %w", id, err)
	}
	return u, nil

}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db(ctx).QueryRow(ctx,
		`SELECT id, email, password_hash, role, created_at
				FROM users
				WHERE email = $1`,
		email,
	)
	u, err := scanUser(row)
	if err != nil {
		return nil, fmt.Errorf("userRepo.GetByEmail (email=%s): %w", email, err)
	}
	return u, nil
}

func (r *userRepo) Create(ctx context.Context, user *domain.User) error {
	_, err := r.db(ctx).Exec(ctx,
		`INSERT INTO users (id, email, password_hash, role, created_at) VALUES ($1, $2, $3, $4, $5)`,
		user.ID, user.Email, user.PasswordHash, user.Role, user.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("userRepo.Create: %w", mapPgError(err))
	}
	return nil
}

func scanUser(row pgx.Row) (*domain.User, error) {
	u := &domain.User{}
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, mapPgError(err)
	}
	return u, nil
}
