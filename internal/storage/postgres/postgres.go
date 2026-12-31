package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db      *pgxpool.Pool
	timeout time.Duration
}

func New(ctx context.Context, databaseURL string, timeout time.Duration) (*Storage, error) {
	const fn = "storage.postgres.New"

	if timeout <= 0 {
		return nil, fmt.Errorf("%s: database timeout must be positive", fn)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("%s: ping: %w", fn, err)
	}
	return &Storage{db: db, timeout: timeout}, nil
}

func (s *Storage) Close() error {
	s.db.Close()
	return nil
}

func foreignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
