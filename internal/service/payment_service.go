package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"zhang2110/payment-system/internal/model"
	"zhang2110/payment-system/internal/store"
)

var (
	ErrInvalidInput  = errors.New("invalid payment input")
	ErrInvalidStatus = errors.New("invalid transaction status transition")
)

type CreatePaymentInput struct {
	OrderID  string `json:"order_id"`
	UserID   string `json:"user_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Method   string `json:"method"`
}

type PaymentService struct {
	store store.TransactionStore
}

func NewPaymentService(s store.TransactionStore) *PaymentService {
	return &PaymentService{store: s}
}

func (s *PaymentService) CreatePayment(input CreatePaymentInput) (model.Transaction, error) {
	if strings.TrimSpace(input.OrderID) == "" || strings.TrimSpace(input.UserID) == "" || input.Amount <= 0 || strings.TrimSpace(input.Currency) == "" || strings.TrimSpace(input.Method) == "" {
		return model.Transaction{}, ErrInvalidInput
	}
	now := time.Now().UTC()
	tx := model.Transaction{
		ID:        fmt.Sprintf("tx_%d", now.UnixNano()),
		OrderID:   input.OrderID,
		UserID:    input.UserID,
		Amount:    input.Amount,
		Currency:  strings.ToUpper(input.Currency),
		Method:    input.Method,
		Status:    model.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.Create(tx); err != nil {
		return model.Transaction{}, err
	}
	return tx, nil
}

func (s *PaymentService) MarkSucceeded(id string) (model.Transaction, error) {
	return s.updateStatus(id, model.StatusSucceeded)
}

func (s *PaymentService) Refund(id string) (model.Transaction, error) {
	return s.updateStatus(id, model.StatusRefunded)
}

func (s *PaymentService) Get(id string) (model.Transaction, error) {
	return s.store.GetByID(id)
}

func (s *PaymentService) List() ([]model.Transaction, error) {
	return s.store.List()
}

func (s *PaymentService) updateStatus(id string, target model.TransactionStatus) (model.Transaction, error) {
	tx, err := s.store.GetByID(id)
	if err != nil {
		return model.Transaction{}, err
	}
	if !isValidTransition(tx.Status, target) {
		return model.Transaction{}, ErrInvalidStatus
	}
	tx.Status = target
	tx.UpdatedAt = time.Now().UTC()
	if err := s.store.Update(tx); err != nil {
		return model.Transaction{}, err
	}
	return tx, nil
}

func isValidTransition(from, to model.TransactionStatus) bool {
	switch from {
	case model.StatusPending:
		return to == model.StatusSucceeded || to == model.StatusFailed
	case model.StatusSucceeded:
		return to == model.StatusRefunded
	default:
		return false
	}
}
