package model

type Account struct {
	ID           int64  `json:"id"`
	BalanceCents uint64 `json:"balance_cents"`
}
