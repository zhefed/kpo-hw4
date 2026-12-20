package model

import "github.com/shopspring/decimal"

// Топики Kafka. Ключ сообщения в обоих — order_id.
const (
	TopicPaymentRequests = "payment-requests"
	TopicPaymentResults  = "payment-results"
)

// PaymentRequest — задача на оплату заказа от Orders. Она же запись inbox.
// decimal в JSON — строка, например "99.90".
type PaymentRequest struct {
	OrderID int64           `json:"order_id"`
	UserID  string          `json:"user_id"`
	Amount  decimal.Decimal `json:"amount"`
}

type PaymentStatus string

const (
	PaymentSuccess PaymentStatus = "SUCCESS"
	PaymentFail    PaymentStatus = "FAIL"
)

// PaymentResult — результат оплаты для Orders.
type PaymentResult struct {
	OrderID int64         `json:"order_id"`
	Status  PaymentStatus `json:"status"`
}

// OutboxMessage — сообщение, которое relay должен отправить в Kafka.
type OutboxMessage struct {
	ID      int64
	Key     string
	Payload []byte
}
