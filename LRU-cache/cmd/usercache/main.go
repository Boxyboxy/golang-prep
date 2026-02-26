package main

import (
	"context"
	"fmt"
	"time"

	"lru-cache/lru"
)

// Use case: backend service caching user profiles (avoids repeated DB hits).
type UserProfile struct {
	ID        string
	Email     string
	Plan      string
	UpdatedAt time.Time
}

func main() {
	ctx := context.Background()

	// Keep only the 2 most recently used profiles.
	cache := lru.New[string, UserProfile](2)

	getProfile := func(userID string) (UserProfile, error) {
		// Fast path: cache hit.
		if p, ok := cache.Get(userID); ok {
			fmt.Printf("cache HIT  user=%s plan=%s\n", userID, p.Plan)
			return p, nil
		}

		// Slow path: DB call, then cache it.
		p, err := loadUserProfileFromDB(ctx, userID)
		if err != nil {
			return UserProfile{}, err
		}
		evicted, evK, evV := cache.Put(userID, p)
		if evicted {
			fmt.Printf("cache EVICT key=%s plan=%s\n", evK, evV.Plan)
		}
		fmt.Printf("cache MISS user=%s plan=%s\n", userID, p.Plan)
		return p, nil
	}

	// Drive the access pattern.
	_, _ = getProfile("u1") // miss
	_, _ = getProfile("u2") // miss
	_, _ = getProfile("u1") // hit (u2 becomes LRU)
	_, _ = getProfile("u3") // miss + evict u2 (cap=2)
	_, _ = getProfile("u2") // miss again (was evicted)
}

func loadUserProfileFromDB(ctx context.Context, userID string) (UserProfile, error) {
	_ = ctx

	// Simulate latency.
	time.Sleep(25 * time.Millisecond)

	plan := "free"
	if userID == "u1" {
		plan = "pro"
	}
	return UserProfile{
		ID:        userID,
		Email:     userID + "@example.com",
		Plan:      plan,
		UpdatedAt: time.Now().UTC(),
	}, nil
}

