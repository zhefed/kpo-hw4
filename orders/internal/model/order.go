package model

import (
	"errors"

	"github.com/shopspring/decimal"
)

type Status string

const (
	StatusNew       Status = "NEW"       // сразу после создания
	StatusFinished  Status = "FINISHED"  // оплата прошла
	StatusCancelled Status = "CANCELLED" // оплата не прошла
)

// Order — заказ пользователя. Каталога товаров нет: сумму и описание присылает пользователь.
type Order struct {
	ID          int64
	UserID      string
	Amount      decimal.Decimal
	Description string
	Status      Status
}

var (
	ErrInvalidAmount      = errors.New("сумма должна быть строкой с числом больше 0 и не больше чем с двумя знаками после запятой")
	ErrInvalidOrderID     = errors.New("id заказа должен быть целым числом")
	ErrMissingDescription = errors.New("поле description обязательно, но может быть пустой строкой")
	ErrOrderNotFound      = errors.New("заказ не найден")
)
