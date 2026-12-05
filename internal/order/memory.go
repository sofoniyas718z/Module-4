package order

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

var ErrOrderNotFound = errors.New("order not found")

type Store interface {
	Create(o *Order) error
	ByID(id string) (*Order, error)
	All() []*Order
	UpdateStatus(id string, status Status) (*Order, error)
}

func (m *MemoryStore) UpdateStatus(id string, status Status) (*Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	o, ok := m.orders[id]
	if !ok {
		return nil, ErrOrderNotFound
	}

	if !o.Status.CanTransitionTo(status) {
		return nil, ErrInvalidStatusTransition
	}

	o.Status = status

	return o, nil
}

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orders: make(map[string]*Order),
	}
}

func (m *MemoryStore) Create(o *Order) error {
	idBytes := make([]byte, 16)

	_, err := rand.Read(idBytes)
	if err != nil {
		return err
	}

	o.ID = hex.EncodeToString(idBytes)
	o.PlacedAt = time.Now().Format(time.RFC3339)

	m.mu.Lock()
	defer m.mu.Unlock()

	m.orders[o.ID] = o

	return nil
}

func (m *MemoryStore) ByID(id string) (*Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	o, ok := m.orders[id]
	if !ok {
		return nil, ErrOrderNotFound
	}

	return o, nil
}
func (m *MemoryStore) All() []*Order {
	m.mu.RLock()
	defer m.mu.RUnlock()

	orders := make([]*Order, 0, len(m.orders))

	for _, o := range m.orders {
		orders = append(orders, o)
	}

	return orders
}
