package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"http-server-skeleton/internal/model"
)

type MemoryUserStore struct {
	mu      sync.Mutex
	byEmail map[string]model.User
}

func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{
		byEmail: make(map[string]model.User),
	}
}

func (s *MemoryUserStore) Create(ctx context.Context, u model.User) (model.User, error) {
	select {
	case <-ctx.Done():
		return model.User{}, ctx.Err()
	default:
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.byEmail[u.Email]; exists {
		return model.User{}, ErrDuplicateEmail
	}

	u.ID = newID()
	u.CreatedAt = time.Now().UTC()
	s.byEmail[u.Email] = u
	return u, nil
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
