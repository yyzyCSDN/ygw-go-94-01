package alarm

import (
	"sync"

	"medicalgas/internal/model"
)

type Manager struct {
	mu        sync.Mutex
	entries   []model.AlarmEntry
	writeback func(string) error
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Raise(sev model.Severity, sourceID string, msg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = append(m.entries, model.AlarmEntry{Severity: sev, SourceID: sourceID, Message: msg})
}

func (m *Manager) SetWriteback(fn func(string) error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writeback = fn
}

func (m *Manager) writebackFn() func(string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.writeback
}

func (m *Manager) Clear(sourceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.entries[:0]
	for _, entry := range m.entries {
		if entry.SourceID != sourceID {
			kept = append(kept, entry)
		}
	}
	m.entries = kept
}

func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.entries)
}

func (m *Manager) Entries() []model.AlarmEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.AlarmEntry, len(m.entries))
	copy(out, m.entries)
	return out
}
