package service

import (
	"context"
	"encoding/json"
	"log"

	"vyshmarket/orders/internal/model"
)

// StatusRepository — обновление статуса заказа.
type StatusRepository interface {
	UpdateStatus(ctx context.Context, id int64, status model.Status) (bool, error)
}

// Results принимает результаты оплаты. Inbox не нужен: обновление статуса идемпотентно.
type Results struct {
	repository StatusRepository
}

func NewResults(repository StatusRepository) *Results {
	return &Results{repository: repository}
}

// Receive переводит заказ из NEW в FINISHED или CANCELLED. Дубль ничего не меняет.
// Некорректное сообщение пропускается: повтор его не исправит.
func (s *Results) Receive(ctx context.Context, payload []byte) error {
	var result model.PaymentResult
	if err := json.Unmarshal(payload, &result); err != nil {
		log.Printf("пропускаю некорректный результат оплаты %s: %v", payload, err)
		return nil
	}

	status := model.StatusCancelled
	if result.Status == model.PaymentSuccess {
		status = model.StatusFinished
	}

	updated, err := s.repository.UpdateStatus(ctx, result.OrderID, status)
	if err != nil {
		return err
	}

	if updated {
		log.Printf("заказ %d: %s", result.OrderID, status)
	} else {
		log.Printf("заказ %d: повторный результат оплаты пропущен", result.OrderID)
	}

	return nil
}
