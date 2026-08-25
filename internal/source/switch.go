package source

import (
	"medicalgas/internal/model"
)

func (m *Manager) SwitchToBackup(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.states[id]
	_ = m.activator.Activate(id)
	st.State = model.SourceBackup
	return nil
}
