package source

import (
	"medicalgas/internal/model"
)

func (m *Manager) SwitchToBackup(id string) error {
	m.mu.Lock()
	st := m.states[id]
	if st == nil {
		m.mu.Unlock()
		return &model.NotRegisteredError{ID: id}
	}
	if st.State == model.SourceBackup {
		m.mu.Unlock()
		return nil
	}
	previous := st.State
	m.switching[id] = true
	m.mu.Unlock()

	err := m.activator.Activate(id)

	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.switching, id)
	if err != nil {
		st.State = previous
		m.alarms.NotifySwitchFailure(id, err)
		return &model.SwitchFailureError{ID: id, Cause: err}
	}
	m.revision++
	st.State = model.SourceBackup
	st.Revision = m.revision
	m.alarms.NotifySwitchSuccess(id)
	return nil
}
