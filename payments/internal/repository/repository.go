// Package repository — PostgreSQL Payments: счета, inbox и outbox.
package repository

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

type Repository struct {
	pool *pgxpool.Pool
}

// New подключается к БД и создаёт таблицы, если их нет.
func New(ctx context.Context, databaseURL string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("подключение к БД: %w", err)
	}

	if _, err := pool.Exec(ctx, schema); err != nil {
		return nil, fmt.Errorf("создание таблиц: %w", err)
	}

	return &Repository{pool: pool}, nil
}
