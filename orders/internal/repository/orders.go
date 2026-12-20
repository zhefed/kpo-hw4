package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"vyshmarket/orders/internal/model"
)

const orderColumns = `id, user_id, amount, description, status`

// CreateOrder одной транзакцией создаёт заказ NEW и задачу на оплату в outbox (outbox, часть 1).
func (r *Repository) CreateOrder(ctx context.Context, userID string, amount decimal.Decimal, description string) (model.Order, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Order{}, fmt.Errorf("начало транзакции: %w", err)
	}
	defer tx.Rollback(ctx)

	order, err := scanOrder(tx.QueryRow(ctx,
		`INSERT INTO orders (user_id, amount, description, status) VALUES ($1, $2, $3, $4) RETURNING `+orderColumns,
		userID, amount, description, model.StatusNew))
	if err != nil {
		return model.Order{}, fmt.Errorf("создание заказа: %w", err)
	}

	payload, err := json.Marshal(model.PaymentRequest{OrderID: order.ID, UserID: userID, Amount: amount})
	if err != nil {
		return model.Order{}, fmt.Errorf("сериализация задачи на оплату: %w", err)
	}

	if _, err := tx.Exec(ctx, `INSERT INTO outbox (message_key, payload) VALUES ($1, $2)`,
		strconv.FormatInt(order.ID, 10), payload); err != nil {
		return model.Order{}, fmt.Errorf("запись в outbox: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Order{}, fmt.Errorf("коммит заказа: %w", err)
	}

	return order, nil
}

// ListOrders возвращает заказы пользователя по возрастанию id.
func (r *Repository) ListOrders(ctx context.Context, userID string) ([]model.Order, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+orderColumns+` FROM orders WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		return nil, fmt.Errorf("чтение заказов: %w", err)
	}
	defer rows.Close()

	orders := []model.Order{}
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("чтение заказов: %w", err)
		}
		orders = append(orders, order)
	}

	return orders, rows.Err()
}

// GetOrder возвращает заказ пользователя. Чужой заказ не отдаётся.
func (r *Repository) GetOrder(ctx context.Context, userID string, id int64) (model.Order, error) {
	order, err := scanOrder(r.pool.QueryRow(ctx,
		`SELECT `+orderColumns+` FROM orders WHERE id = $1 AND user_id = $2`, id, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, model.ErrOrderNotFound
	}

	if err != nil {
		return model.Order{}, fmt.Errorf("чтение заказа: %w", err)
	}

	return order, nil
}

// UpdateStatus меняет статус только у заказа в статусе NEW.
// Возвращает false, если менять нечего: это дубль результата оплаты.
func (r *Repository) UpdateStatus(ctx context.Context, id int64, status model.Status) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE orders SET status = $2 WHERE id = $1 AND status = $3`, id, status, model.StatusNew)
	if err != nil {
		return false, fmt.Errorf("обновление статуса заказа %d: %w", id, err)
	}

	return tag.RowsAffected() == 1, nil
}

func scanOrder(row pgx.Row) (model.Order, error) {
	var order model.Order
	err := row.Scan(&order.ID, &order.UserID, &order.Amount, &order.Description, &order.Status)

	return order, err
}
