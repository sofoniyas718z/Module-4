package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"sync"
	"time"
)

type RefreshStore struct {
	mu     sync.Mutex
	tokens map[[32]byte]refreshRecord
}

type refreshRecord struct {
	userID    string
	expiresAt time.Time
}

func NewRefreshStore() *RefreshStore {
	return &RefreshStore{
		tokens: make(map[[32]byte]refreshRecord),
	}
}

func (s *RefreshStore) Create(userID string) (string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}

	token := base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := sha256.Sum256([]byte(token))

	s.mu.Lock()
	defer s.mu.Unlock()

	s.tokens[hash] = refreshRecord{
		userID:    userID,
		expiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	return token, nil
}

func (s *RefreshStore) Consume(token string) (string, bool) {
	hash := sha256.Sum256([]byte(token))

	s.mu.Lock()
	defer s.mu.Unlock()

	record, ok := s.tokens[hash]
	if !ok {
		return "", false
	}

	delete(s.tokens, hash)

	if time.Now().After(record.expiresAt) {
		return "", false
	}

	return record.userID, true
}
