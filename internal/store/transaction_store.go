package store

import (
	"errors"
	"sync"

	"zhang2110/payment-system/internal/model"
)

var ErrNotFound = errors.New("transaction not found")

type TransactionStore interface {
	Create(tx model.Transaction) error
	GetByID(id string) (model.Transaction, error)
	Update(tx model.Transaction) error
	List() ([]model.Transaction, error)
}

type MemoryTransactionStore struct {
	mu   sync.RWMutex
	data map[string]model.Transaction
}

func NewMemoryTransactionStore() *MemoryTransactionStore {
	return &MemoryTransactionStore{data: make(map[string]model.Transaction)}
}

func (s *MemoryTransactionStore) Create(tx model.Transaction) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[tx.ID] = tx
	return nil
}

func (s *MemoryTransactionStore) GetByID(id string) (model.Transaction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tx, ok := s.data[id]
	if !ok {
		return model.Transaction{}, ErrNotFound
	}
	return tx, nil
}

func (s *MemoryTransactionStore) Update(tx model.Transaction) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[tx.ID]; !ok {
		return ErrNotFound
	}
	s.data[tx.ID] = tx
	return nil
}

func (s *MemoryTransactionStore) List() ([]model.Transaction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]model.Transaction, 0, len(s.data))
	for _, tx := range s.data {
		items = append(items, tx)
	}
	return items, nil
}
