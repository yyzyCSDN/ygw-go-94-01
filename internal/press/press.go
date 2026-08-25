package press

import (
	"sync"

	"medicalgas/internal/model"
)

type Monitor struct {
	mu       sync.RWMutex
	current  model.Reading
	revision int64
}

func NewMonitor() *Monitor {
	return &Monitor{current: model.Reading{OK: false}}
}

func (m *Monitor) Apply(r model.Reading) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.current = r
	m.revision++
}

func (m *Monitor) Current() model.Reading {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

func (m *Monitor) Revision() int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.revision
}
