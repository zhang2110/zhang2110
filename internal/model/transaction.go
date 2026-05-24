package model

import "time"

type TransactionStatus string

const (
	StatusPending   TransactionStatus = "pending"
	StatusSucceeded TransactionStatus = "succeeded"
	StatusFailed    TransactionStatus = "failed"
	StatusRefunded  TransactionStatus = "refunded"
)

type Transaction struct {
	ID        string            `json:"id"`
	OrderID   string            `json:"order_id"`
	UserID    string            `json:"user_id"`
	Amount    int64             `json:"amount"`
	Currency  string            `json:"currency"`
	Method    string            `json:"method"`
	Status    TransactionStatus `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}
