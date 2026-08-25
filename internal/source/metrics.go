package source

import (
	"medicalgas/internal/model"
)

func (m *Manager) SourceCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.states)
}

func (m *Manager) RegisteredCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, st := range m.states {
		if st.Registered {
			count++
		}
	}
	return count
}

func (m *Manager) RestoredCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, st := range m.states {
		if st.State == model.SourceRestored {
			count++
		}
	}
	return count
}

func (m *Manager) BackupCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, st := range m.states {
		if st.State == model.SourceBackup {
			count++
		}
	}
	return count
}
