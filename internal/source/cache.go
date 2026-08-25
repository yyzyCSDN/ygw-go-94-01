package source

import (
	"context"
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
	if _, ok := m.cache[id]; !ok {
		return
	}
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
	return nil
}
