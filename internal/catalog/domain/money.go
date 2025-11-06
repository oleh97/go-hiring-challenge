package domain

import (
	"encoding/json"
	"errors"
)

type Money struct {
	amount   int64
	currency string
}

func NewMoney(amountMinor int64, currency string) Money {
	return Money{amount: amountMinor, currency: currency}
}

func (m Money) AmountMinor() int64    { return m.amount }
func (m Money) Currency() string      { return m.currency }
func (m Money) IsZero() bool          { return m.amount == 0 }
func (m Money) Equal(o Money) bool    { return m.amount == o.amount && m.currency == o.currency }
func (m Money) LessThan(o Money) bool { return m.amount < o.amount && m.currency == o.currency }

// MarshalJSON exposes a stable shape: {"amount":12345, "currency":"EUR"}
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	}{Amount: m.amount, Currency: m.currency})
}

func (m *Money) UnmarshalJSON(b []byte) error {
	var v struct {
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	if v.Currency == "" {
		return errors.New("money.currency required")
	}
	*m = Money{amount: v.Amount, currency: v.Currency}
	return nil
}
