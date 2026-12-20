package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"vyshmarket/payments/internal/model"
)

// CreateAccount создаёт счёт с нулевым балансом. Второй счёт пользователю не создаётся.
func (r *Repository) CreateAccount(ctx context.Context, userID string) (model.Account, error) {
	tag, err := r.pool.Exec(ctx,
		`INSERT INTO accounts (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID)
	if err != nil {
		return model.Account{}, fmt.Errorf("создание счёта: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return model.Account{}, model.ErrAccountExists
	}

	return model.Account{UserID: userID, Balance: decimal.Zero}, nil
}

func (r *Repository) GetAccount(ctx context.Context, userID string) (model.Account, error) {
	var balance decimal.Decimal
	err := r.pool.QueryRow(ctx, `SELECT balance FROM accounts WHERE user_id = $1`, userID).Scan(&balance)

	return account(userID, balance, err)
}

// AddMoney пополняет счёт одним атомарным UPDATE: параллельные пополнения и списания не теряются.
func (r *Repository) AddMoney(ctx context.Context, userID string, amount decimal.Decimal) (model.Account, error) {
	var balance decimal.Decimal
	err := r.pool.QueryRow(ctx,
		`UPDATE accounts SET balance = balance + $2 WHERE user_id = $1 RETURNING balance`,
		userID, amount).Scan(&balance)

	return account(userID, balance, err)
}

func account(userID string, balance decimal.Decimal, err error) (model.Account, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Account{}, model.ErrAccountNotFound
	}

	if err != nil {
		return model.Account{}, fmt.Errorf("чтение счёта: %w", err)
	}

	return model.Account{UserID: userID, Balance: balance}, nil
}
