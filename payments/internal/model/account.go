package model

import (
	"errors"

	"github.com/shopspring/decimal"
)

// Account — счёт пользователя. У пользователя не больше одного счёта.
type Account struct {
	UserID  string
	Balance decimal.Decimal
}

var (
	ErrInvalidAmount   = errors.New("сумма должна быть строкой с числом больше 0 и не больше чем с двумя знаками после запятой")
	ErrAccountExists   = errors.New("счёт уже существует")
	ErrAccountNotFound = errors.New("счёт не найден")
)
