package service

import (
	"context"
	"log"

	"vyshmarket/payments/internal/model"
)

// OutboxRepository — outbox исходящих сообщений.
type OutboxRepository interface {
	PendingOutbox(ctx context.Context, limit int) ([]model.OutboxMessage, error)
	MarkSent(ctx context.Context, ids []int64) error
}

// Publisher отправляет сообщения в брокер и ждёт подтверждения.
type Publisher interface {
	Publish(ctx context.Context, messages []model.OutboxMessage) error
}

// Relay — outbox, часть 2: переносит сообщения из outbox в Kafka.
type Relay struct {
	repository OutboxRepository
	publisher  Publisher
}

func NewRelay(repository OutboxRepository, publisher Publisher) *Relay {
	return &Relay{repository: repository, publisher: publisher}
}

// Run раз в секунду отправляет до 100 сообщений и помечает их отправленными.
// Если отправка не удалась, сообщения уйдут на следующем тике. Если сервис упадёт
// между отправкой и пометкой, сообщения уйдут повторно — дубли гасит получатель.
func (r *Relay) Run(ctx context.Context) {
	runEvery(ctx, func() {
		messages, err := r.repository.PendingOutbox(ctx, batchSize)
		if err != nil {
			log.Print(err)
			return
		}

		if len(messages) == 0 {
			return
		}

		if err := r.publisher.Publish(ctx, messages); err != nil {
			log.Printf("отправка outbox: %v", err)
			return
		}

		ids := make([]int64, len(messages))
		for i, message := range messages {
			ids[i] = message.ID
		}

		if err := r.repository.MarkSent(ctx, ids); err != nil {
			log.Print(err)
		}
	})
}
