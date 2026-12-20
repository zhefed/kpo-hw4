// Package service — сценарии Orders: заказы, приём результатов оплаты, outbox relay.
package service

import (
	"context"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"vyshmarket/orders/internal/model"
)

// Relay раз в interval берёт до batchSize сообщений.
const (
	interval  = time.Second
	batchSize = 100
)

// OrderRepository — хранилище заказов.
type OrderRepository interface {
	CreateOrder(ctx context.Context, userID string, amount decimal.Decimal, description string) (model.Order, error)
	ListOrders(ctx context.Context, userID string) ([]model.Order, error)
	GetOrder(ctx context.Context, userID string, id int64) (model.Order, error)
}

type Orders struct {
	repository OrderRepository
}

func NewOrders(repository OrderRepository) *Orders {
	return &Orders{repository: repository}
}

// Create создаёт заказ NEW. Оплата запускается асинхронно через outbox.
// Есть ли у пользователя счёт, не проверяется: если нет, заказ станет CANCELLED.
func (s *Orders) Create(ctx context.Context, userID, rawAmount, description string) (model.Order, error) {
	amount, err := model.ParseAmount(rawAmount)
	if err != nil {
		return model.Order{}, err
	}

	return s.repository.CreateOrder(ctx, userID, amount, description)
}

// List возвращает заказы пользователя.
func (s *Orders) List(ctx context.Context, userID string) ([]model.Order, error) {
	return s.repository.ListOrders(ctx, userID)
}

// Get возвращает заказ пользователя по id из пути.
func (s *Orders) Get(ctx context.Context, userID, rawID string) (model.Order, error) {
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		return model.Order{}, model.ErrInvalidOrderID
	}

	return s.repository.GetOrder(ctx, userID, id)
}

// runEvery вызывает step раз в interval, пока не отменён ctx.
func runEvery(ctx context.Context, step func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			step()
		}
	}
}
