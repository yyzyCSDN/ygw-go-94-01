package source

import (
	"medicalgas/internal/model"
)

func (m *Manager) SnapshotAll() []model.SourceSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.SourceSnapshot, 0, len(m.states))
	for _, st := range m.states {
		out = append(out, model.SourceSnapshot{ID: st.ID, State: st.State, Manual: st.Manual, Revision: st.Revision})
	}
	return out
}

func (m *Manager) Recover(snapshots []model.SourceSnapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, snap := range firstByID(snapshots) {
		if snap.ID == "" {
			continue
		}
		m.restoreSnapshot(snap)
	}
	return nil
}

func (m *Manager) restoreSnapshot(snap model.SourceSnapshot) {
	st, ok := m.states[snap.ID]
	if !ok {
		st = &model.SourceStatus{ID: snap.ID, Registered: true}
		m.states[snap.ID] = st
	}
	m.applySnapshot(st, snap)
}

func (m *Manager) applySnapshot(st *model.SourceStatus, snap model.SourceSnapshot) {
	st.State = snap.State
	st.Manual = snap.Manual
	st.Revision = snap.Revision
}

func firstByID(snapshots []model.SourceSnapshot) []model.SourceSnapshot {
	byID := make(map[string]model.SourceSnapshot)
	for _, snap := range snapshots {
		if _, ok := byID[snap.ID]; !ok {
			byID[snap.ID] = snap
		}
	}
	out := make([]model.SourceSnapshot, 0, len(byID))
	for _, snap := range byID {
		out = append(out, snap)
	}
	return out
}
