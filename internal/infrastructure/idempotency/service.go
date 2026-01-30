package idempotency

import (
	"sync"
	"time"
)

const (
	DefaultTTL = 24 * time.Hour
)

type Response struct {
	StatusCode int
	Body       []byte
	CreatedAt  time.Time
}

type Service struct {
	mu    sync.RWMutex
	cache map[string]*Response
	ttl   time.Duration
}

func NewService() *Service {
	return NewServiceWithTTL(DefaultTTL)
}

func NewServiceWithTTL(ttl time.Duration) *Service {
	s := &Service{
		cache: make(map[string]*Response),
		ttl:   ttl,
	}
	go s.cleanup()
	return s
}

func (s *Service) Get(key string) (*Response, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	resp, ok := s.cache[key]
	if !ok {
		return nil, false
	}
	if time.Since(resp.CreatedAt) > s.ttl {
		return nil, false
	}
	return resp, true
}

func (s *Service) Set(key string, statusCode int, body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[key] = &Response{
		StatusCode: statusCode,
		Body:       body,
		CreatedAt:  time.Now(),
	}
}

func (s *Service) cleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for key, resp := range s.cache {
			if now.Sub(resp.CreatedAt) > s.ttl {
				delete(s.cache, key)
			}
		}
		s.mu.Unlock()
	}
}
