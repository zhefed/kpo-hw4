package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"vyshmarket/payments/internal/model"
)

// SaveToInbox сохраняет задачу на оплату (inbox, часть 1). Дубль по order_id не вставляется.
func (r *Repository) SaveToInbox(ctx context.Context, request model.PaymentRequest) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO inbox (order_id, user_id, amount) VALUES ($1, $2, $3) ON CONFLICT (order_id) DO NOTHING`,
		request.OrderID, request.UserID, request.Amount)
	if err != nil {
		return fmt.Errorf("сохранение в inbox: %w", err)
	}

	return nil
}

// PendingInbox возвращает необработанные задачи по возрастанию order_id.
func (r *Repository) PendingInbox(ctx context.Context, limit int) ([]model.PaymentRequest, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT order_id, user_id, amount FROM inbox WHERE processed_at IS NULL ORDER BY order_id LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("чтение inbox: %w", err)
	}
	defer rows.Close()

	var requests []model.PaymentRequest
	for rows.Next() {
		var request model.PaymentRequest
		if err := rows.Scan(&request.OrderID, &request.UserID, &request.Amount); err != nil {
			return nil, fmt.Errorf("чтение inbox: %w", err)
		}
		requests = append(requests, request)
	}

	return requests, rows.Err()
}

// ProcessPayment оплачивает заказ (inbox, часть 2). Одной транзакцией:
// списывает деньги условным CAS, пишет результат в outbox и помечает задачу обработанной.
func (r *Repository) ProcessPayment(ctx context.Context, request model.PaymentRequest) (model.PaymentStatus, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("начало транзакции: %w", err)
	}
	defer tx.Rollback(ctx)

	// Ни одной строки: счёта нет или денег не хватает. Оба случая — FAIL.
	tag, err := tx.Exec(ctx,
		`UPDATE accounts SET balance = balance - $2 WHERE user_id = $1 AND balance >= $2`,
		request.UserID, request.Amount)
	if err != nil {
		return "", fmt.Errorf("списание: %w", err)
	}

	status := model.PaymentFail
	if tag.RowsAffected() == 1 {
		status = model.PaymentSuccess
	}

	payload, err := json.Marshal(model.PaymentResult{OrderID: request.OrderID, Status: status})
	if err != nil {
		return "", fmt.Errorf("сериализация результата: %w", err)
	}

	if _, err := tx.Exec(ctx, `INSERT INTO outbox (message_key, payload) VALUES ($1, $2)`,
		strconv.FormatInt(request.OrderID, 10), payload); err != nil {
		return "", fmt.Errorf("запись в outbox: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE inbox SET processed_at = now() WHERE order_id = $1`, request.OrderID); err != nil {
		return "", fmt.Errorf("пометка inbox: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("коммит оплаты: %w", err)
	}

	return status, nil
}
