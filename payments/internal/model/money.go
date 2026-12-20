// Package model — счёт, деньги, сообщения и ошибки Payments.
package model

import "github.com/shopspring/decimal"

// ParseAmount разбирает сумму: больше 0 и не больше чем с двумя знаками после запятой.
func ParseAmount(raw string) (decimal.Decimal, error) {
	amount, err := decimal.NewFromString(raw)
	if err != nil || !amount.IsPositive() || !amount.Equal(amount.Round(2)) {
		return decimal.Decimal{}, ErrInvalidAmount
	}

	return amount, nil
}
