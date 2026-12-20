// Package service — сценарии Payments: счета, оплата заказов, outbox relay.
package service

import (
	"context"

	"github.com/shopspring/decimal"

	"vyshmarket/payments/internal/model"
)

// AccountRepository — хранилище счетов.
type AccountRepository interface {
	CreateAccount(ctx context.Context, userID string) (model.Account, error)
	GetAccount(ctx context.Context, userID string) (model.Account, error)
	AddMoney(ctx context.Context, userID string, amount decimal.Decimal) (model.Account, error)
}

type Accounts struct {
	repository AccountRepository
}

func NewAccounts(repository AccountRepository) *Accounts {
	return &Accounts{repository: repository}
}

// Create создаёт счёт с нулевым балансом.
func (s *Accounts) Create(ctx context.Context, userID string) (model.Account, error) {
	return s.repository.CreateAccount(ctx, userID)
}

// Get возвращает счёт с балансом.
func (s *Accounts) Get(ctx context.Context, userID string) (model.Account, error) {
	return s.repository.GetAccount(ctx, userID)
}

// Add пополняет счёт на положительную сумму.
func (s *Accounts) Add(ctx context.Context, userID, rawAmount string) (model.Account, error) {
	amount, err := model.ParseAmount(rawAmount)
	if err != nil {
		return model.Account{}, err
	}

	return s.repository.AddMoney(ctx, userID, amount)
}
