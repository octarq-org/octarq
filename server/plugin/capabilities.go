package plugin

import (
	"context"
	"sync"
)

type CapabilityStore struct {
	mu    sync.Mutex
	byOrg map[uint]map[string]bool
}

func NewCapabilityStore() *CapabilityStore {
	return &CapabilityStore{byOrg: make(map[uint]map[string]bool)}
}

func (s *CapabilityStore) Get(orgID uint) (map[string]bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	set, ok := s.byOrg[orgID]
	return set, ok
}

func (s *CapabilityStore) Put(orgID uint, set map[string]bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byOrg[orgID] = set
}

type capabilityStoreKey struct{}

func WithCapabilityStore(ctx context.Context) context.Context {
	if ctx == nil {
		return ctx
	}
	return context.WithValue(ctx, capabilityStoreKey{}, NewCapabilityStore())
}

func CapabilityStoreFromContext(ctx context.Context) *CapabilityStore {
	if ctx == nil {
		return nil
	}
	store, _ := ctx.Value(capabilityStoreKey{}).(*CapabilityStore)
	return store
}
