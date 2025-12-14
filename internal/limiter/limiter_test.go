package limiter

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type MockStorage struct {
	mu    sync.Mutex
	store map[string]mockItem
}

type mockItem struct {
	value      interface{}
	expiration time.Time
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		store: make(map[string]mockItem),
	}
}

func (m *MockStorage) cleanExpired() {
	now := time.Now()
	for key, item := range m.store {
		if !item.expiration.IsZero() && now.After(item.expiration) {
			delete(m.store, key)
		}
	}
}

func (m *MockStorage) Increment(ctx context.Context, key string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanExpired()

	item, exists := m.store[key]
	count := 1
	if exists {
		if c, ok := item.value.(int); ok {
			count = c + 1
		}
	}

	m.store[key] = mockItem{
		value:      count,
		expiration: time.Now().Add(time.Second),
	}

	return count, nil
}

func (m *MockStorage) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanExpired()

	m.store[key] = mockItem{
		value:      value,
		expiration: time.Now().Add(expiration),
	}
	return nil
}

func (m *MockStorage) Exists(ctx context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanExpired()

	_, exists := m.store[key]
	return exists, nil
}

func (m *MockStorage) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanExpired()

	if _, exists := m.store[key]; exists {
		return false, nil
	}

	m.store[key] = mockItem{
		value:      value,
		expiration: time.Now().Add(expiration),
	}
	return true, nil
}

func TestRateLimiter_IsAllowed(t *testing.T) {
	ctx := context.Background()
	storage := NewMockStorage()
	rateLimiter := NewRateLimiter(storage)

	key := "192.168.1.1"
	maxRequests := 3
	blockDuration := 2 * time.Second

	assert.True(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration), "1ª requisição deveria ser permitida")
	assert.True(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration), "2ª requisição deveria ser permitida")
	assert.True(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration), "3ª requisição deveria ser permitida")
	assert.False(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration), "4ª requisição deveria ser bloqueada")
	assert.False(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration), "Requisição durante o bloqueio deveria ser negada")

	blockerKey := "block:" + key
	isBlocked, _ := storage.Exists(ctx, blockerKey)
	assert.True(t, isBlocked, "Chave de bloqueio deveria existir")

	time.Sleep(blockDuration)

	isBlocked, _ = storage.Exists(ctx, blockerKey)
	assert.False(t, isBlocked, "Chave de bloqueio deveria ter expirado")

	assert.True(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration), "Requisição após o bloqueio deveria ser permitida")

	errorStorage := &ErrorStorage{}
	errorLimiter := NewRateLimiter(errorStorage)
	assert.True(t, errorLimiter.IsAllowed(ctx, "some-key", 5, time.Second), "Deveria permitir em caso de erro no storage")
}

type ErrorStorage struct{}

func (e *ErrorStorage) Increment(ctx context.Context, key string) (int, error) {
	return 0, errors.New("falha de armazenamento")
}
func (e *ErrorStorage) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return errors.New("falha de armazenamento")
}
func (e *ErrorStorage) Exists(ctx context.Context, key string) (bool, error) {
	return false, errors.New("falha de armazenamento")
}
func (e *ErrorStorage) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return false, errors.New("falha de armazenamento")
}

func TestRateLimiter_CounterReset(t *testing.T) {
	ctx := context.Background()
	storage := NewMockStorage()
	rateLimiter := NewRateLimiter(storage)

	key := "10.0.0.1"
	maxRequests := 2
	blockDuration := 1 * time.Second

	assert.True(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration))
	assert.True(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration))

	time.Sleep(1100 * time.Millisecond)

	assert.True(t, rateLimiter.IsAllowed(ctx, key, maxRequests, blockDuration), "Contador deveria resetar após 1 segundo")
}
