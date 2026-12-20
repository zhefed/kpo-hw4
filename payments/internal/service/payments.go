package service

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"vyshmarket/payments/internal/model"
)

// Фоновые процессы раз в interval берут до batchSize записей.
const (
	interval  = time.Second
	batchSize = 100
)

// InboxRepository — inbox задач на оплату.
type InboxRepository interface {
	SaveToInbox(ctx context.Context, request model.PaymentRequest) error
	PendingInbox(ctx context.Context, limit int) ([]model.PaymentRequest, error)
	ProcessPayment(ctx context.Context, request model.PaymentRequest) (model.PaymentStatus, error)
}

type Payments struct {
	repository InboxRepository
}

func NewPayments(repository InboxRepository) *Payments {
	return &Payments{repository: repository}
}

// Receive — inbox, часть 1: сохраняет задачу на оплату из Kafka.
// Некорректное сообщение пропускается: повтор его не исправит.
func (s *Payments) Receive(ctx context.Context, payload []byte) error {
	var request model.PaymentRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		log.Printf("пропускаю некорректную задачу на оплату %s: %v", payload, err)
		return nil
	}

	return s.repository.SaveToInbox(ctx, request)
}

// ProcessInbox — inbox, часть 2: раз в секунду оплачивает до 100 сохранённых заказов.
func (s *Payments) ProcessInbox(ctx context.Context) {
	runEvery(ctx, func() {
		requests, err := s.repository.PendingInbox(ctx, batchSize)
		if err != nil {
			log.Print(err)
			return
		}

		for _, request := range requests {
			status, err := s.repository.ProcessPayment(ctx, request)
			if err != nil {
				log.Printf("оплата заказа %d: %v", request.OrderID, err)
				return // повторим со следующего тика, порядок сохранится
			}
			log.Printf("заказ %d: %s", request.OrderID, status)
		}
	})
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
