package infrastructure

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// Запрос не нашёл ни одной строки
	ErrNotFound = errors.New("not found")

	// Нарушение UNIQUE
	ErrAlreadyExists = errors.New("already exists")

	// Нарушение CHECK/FK
	ErrConflict = errors.New("integrity constraint violation")
)

const (
	pgErrUniqueViolation     = "23505"
	pgErrForeignKeyViolation = "23503"
	pgErrCheckViolation      = "23514"
)

func mapPgError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgErrUniqueViolation:
			return fmt.Errorf("%w: %s", ErrAlreadyExists, pgErr.Detail)
		case pgErrForeignKeyViolation:
			return fmt.Errorf("%w: %s", ErrConflict, pgErr.Detail)
		case pgErrCheckViolation:
			return fmt.Errorf("%w: %s", ErrConflict, pgErr.Detail)
		}
	}

	return err
}
