package source

import (
	"context"
	"time"

	"medicalgas/internal/model"
)

func (m *Manager) CachePressure(id string, pressure float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cache[id] = pressure
	m.cacheRev[id]++
}

func (m *Manager) InvalidateCache(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.cache, id)
	m.cacheRev[id]++
}

func (m *Manager) InvalidateAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.cache {
		delete(m.cache, id)
		m.cacheRev[id]++
	}
}

func (m *Manager) CachedPressure(id string) (float64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.cache[id]
	return value, ok
}

func (m *Manager) CacheRevision(id string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cacheRev[id]
}

func (m *Manager) WaitRestored(ctx context.Context, id string) error {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if m.CurrentState(id) == model.SourceRestored {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
