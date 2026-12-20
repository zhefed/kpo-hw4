package repository

import (
	"context"
	"fmt"

	"vyshmarket/payments/internal/model"
)

// PendingOutbox возвращает неотправленные сообщения в порядке записи.
func (r *Repository) PendingOutbox(ctx context.Context, limit int) ([]model.OutboxMessage, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, message_key, payload FROM outbox WHERE sent_at IS NULL ORDER BY id LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("чтение outbox: %w", err)
	}
	defer rows.Close()

	var messages []model.OutboxMessage
	for rows.Next() {
		var message model.OutboxMessage
		if err := rows.Scan(&message.ID, &message.Key, &message.Payload); err != nil {
			return nil, fmt.Errorf("чтение outbox: %w", err)
		}
		messages = append(messages, message)
	}

	return messages, rows.Err()
}

// MarkSent помечает сообщения отправленными. Записи не удаляются, история остаётся.
func (r *Repository) MarkSent(ctx context.Context, ids []int64) error {
	if _, err := r.pool.Exec(ctx, `UPDATE outbox SET sent_at = now() WHERE id = ANY($1)`, ids); err != nil {
		return fmt.Errorf("пометка outbox: %w", err)
	}

	return nil
}
