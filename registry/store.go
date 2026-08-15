package registry

import (
	"sync"
	"example.com/go55/flag"
)

type Store struct {
	mu sync.RWMutex
	items map[string]flag.RolloutRule
}

func New() *Store { return &Store{items: make(map[string]flag.RolloutRule)} }

func (s *Store) Save(e flag.RolloutRule) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (flag.RolloutRule, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
