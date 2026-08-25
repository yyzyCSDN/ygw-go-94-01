package zone

import (
	"sync"

	"medicalgas/internal/model"
	"medicalgas/internal/source"
)

type Manager struct {
	mu     sync.Mutex
	zones  map[string]*model.ZoneSupply
	source *source.Manager
	seq    int64
}

func NewManager(src *source.Manager) *Manager {
	return &Manager{zones: make(map[string]*model.ZoneSupply), source: src}
}

func (m *Manager) AddZone(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.zones[id]; exists {
		return
	}
	m.zones[id] = &model.ZoneSupply{ID: id, Active: false}
}

func (m *Manager) UpdatePressure(id string, pressure float64) {
	m.mu.Lock()
	z, ok := m.zones[id]
	if !ok {
		m.mu.Unlock()
		return
	}
	z.Pressure = pressure
	m.mu.Unlock()
	// Invalidate the source pressure cache so the next switch/failover
	// decision reads the freshly written pressure instead of the stale
	// value populated by the previous MonitorOnce cycle.
	if m.source != nil {
		m.source.InvalidateCache(id)
	}
}

func (m *Manager) Redispatch(seq int64, sourceID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq = seq
	m.dispatchZones(sourceID, seq)
	return nil
}

func (m *Manager) dispatchZones(sourceID string, seq int64) {
	for _, z := range m.zones {
		z.SourceID = sourceID
		z.Sequence = seq
		z.Active = true
		z.Validated = false
	}
}

func (m *Manager) Zone(id string) model.ZoneSupply {
	m.mu.Lock()
	defer m.mu.Unlock()
	if z, ok := m.zones[id]; ok {
		return *z
	}
	return model.ZoneSupply{ID: id}
}

func (m *Manager) Sequence() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.seq
}

func (m *Manager) Zones() []model.ZoneSupply {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.ZoneSupply, 0, len(m.zones))
	for _, z := range m.zones {
		out = append(out, *z)
	}
	return out
}
