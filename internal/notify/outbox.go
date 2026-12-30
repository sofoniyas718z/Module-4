package notify

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

var ErrOutboxItemNotFound = errors.New("outbox item not found")

type OutboxItem struct {
	ID           string
	Notification Notification
	CreatedAt    time.Time
	Sent         bool
}

type OutboxStore interface {
	Add(n Notification) error
	Pending() []OutboxItem
	MarkSent(id string) error
}

type MemoryOutbox struct {
	mu    sync.RWMutex
	items map[string]OutboxItem
}

func NewMemoryOutbox() *MemoryOutbox {
	return &MemoryOutbox{
		items: make(map[string]OutboxItem),
	}
}

func (m *MemoryOutbox) Add(n Notification) error {
	idBytes := make([]byte, 16)

	if _, err := rand.Read(idBytes); err != nil {
		return err
	}

	id := hex.EncodeToString(idBytes)

	item := OutboxItem{
		ID:           id,
		Notification: n,
		CreatedAt:    time.Now(),
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.items[id] = item

	return nil
}

func (m *MemoryOutbox) Pending() []OutboxItem {
	m.mu.RLock()
	defer m.mu.RUnlock()

	items := make([]OutboxItem, 0)

	for _, item := range m.items {
		if !item.Sent {
			items = append(items, item)
		}
	}

	return items
}

func (m *MemoryOutbox) MarkSent(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, ok := m.items[id]
	if !ok {
		return ErrOutboxItemNotFound
	}

	item.Sent = true
	m.items[id] = item

	return nil
}
