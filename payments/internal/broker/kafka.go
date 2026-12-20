// Package broker — Kafka: отправка сообщений и чтение с ручным коммитом offset.
package broker

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"vyshmarket/payments/internal/model"
)

// Пауза перед повтором после ошибки.
const retryDelay = time.Second

type Publisher struct {
	writer *kafka.Writer
}

func NewPublisher(address, topic string) *Publisher {
	return &Publisher{writer: &kafka.Writer{
		Addr:     kafka.TCP(address),
		Topic:    topic,
		Balancer: &kafka.Hash{}, // сообщения с одним ключом попадают в одну партицию
		// Ждём подтверждения от брокера: только после него запись outbox помечается отправленной.
		RequiredAcks:           kafka.RequireAll,
		AllowAutoTopicCreation: true,
		BatchTimeout:           10 * time.Millisecond,
	}}
}

// Publish отправляет сообщения и ждёт подтверждения брокера.
func (p *Publisher) Publish(ctx context.Context, messages []model.OutboxMessage) error {
	batch := make([]kafka.Message, len(messages))
	for i, message := range messages {
		batch[i] = kafka.Message{Key: []byte(message.Key), Value: message.Payload}
	}

	return p.writer.WriteMessages(ctx, batch...)
}

// Consume читает топик в группе. Offset коммитится только после успешной обработки:
// если сервис упадёт раньше, Kafka доставит сообщение снова (at-least-once).
// Если handle вернул ошибку, то же сообщение обрабатывается повторно, пока не получится.
// После отмены ctx reader закрывается и выходит из группы: новый экземпляр сервиса
// получает партиции сразу, а не через session timeout.
func Consume(ctx context.Context, address, topic, group string, handle func(context.Context, []byte) error) {
	waitForTopic(ctx, address, topic)

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{address},
		Topic:   topic,
		GroupID: group,
	})
	defer reader.Close()

	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("чтение %s: %v", topic, err)
			time.Sleep(retryDelay)
			continue
		}

		for {
			err := handle(ctx, message.Value)
			if err == nil {
				break
			}
			if ctx.Err() != nil {
				return // offset не закоммичен: сообщение получит следующий запуск
			}
			log.Printf("обработка сообщения из %s: %v", topic, err)
			time.Sleep(retryDelay)
		}

		if err := reader.CommitMessages(ctx, message); err != nil {
			log.Printf("коммит offset %s: %v", topic, err)
		}
	}
}

// waitForTopic ждёт, пока топик появится. Топики создаются автоматически, а consumer,
// вступивший в группу до появления топика, получает 0 партиций и не читает ничего.
func waitForTopic(ctx context.Context, address, topic string) {
	for ctx.Err() == nil {
		conn, err := kafka.DialContext(ctx, "tcp", address)
		if err == nil {
			partitions, err := conn.ReadPartitions(topic)
			conn.Close()
			if err == nil && len(partitions) > 0 {
				return
			}
		}
		time.Sleep(retryDelay)
	}
}
