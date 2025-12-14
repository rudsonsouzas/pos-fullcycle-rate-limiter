package limiter

import (
	"context"
	"fmt"
	"time"

	"rate-limiter/internal/storage"
)

const (
	requestCounterPrefix = "requests"
	blockerPrefix        = "block"
)

type RateLimiter struct {
	store storage.Storage
}

func NewRateLimiter(store storage.Storage) *RateLimiter {
	return &RateLimiter{store: store}
}

func (rl *RateLimiter) IsAllowed(ctx context.Context, key string, maxRequests int, blockDuration time.Duration) bool {
	blockerKey := fmt.Sprintf("%s:%s", blockerPrefix, key)

	isBlocked, err := rl.store.Exists(ctx, blockerKey)
	if err != nil {
		fmt.Printf("Erro ao verificar bloqueio para a chave %s: %v\n", key, err)
		return true
	}
	if isBlocked {
		return false
	}

	requestKey := fmt.Sprintf("%s:%s", requestCounterPrefix, key)

	count, err := rl.store.Increment(ctx, requestKey)
	if err != nil {
		fmt.Printf("Erro ao incrementar contador para a chave %s: %v\n", key, err)
		return true
	}

	if count > maxRequests {
		_, err := rl.store.SetNX(ctx, blockerKey, 1, blockDuration)
		if err != nil {
			fmt.Printf("Erro ao definir bloqueio para a chave %s: %v\n", key, err)
		}
		return false
	}

	return true
}
