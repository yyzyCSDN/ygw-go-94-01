package alarm

import (
	"errors"

	"medicalgas/internal/model"
)

func (m *Manager) Recover(sourceID string) error {
	if sourceID == "" {
		return errors.New("empty source id")
	}
	writeback := m.writebackFn()
	if writeback == nil {
		return errors.New("writeback not configured")
	}
	if err := writeback(sourceID); err != nil {
		return m.writebackFailure(sourceID, err)
	}
	m.Clear(sourceID)
	return nil
}

func (m *Manager) writebackFailure(sourceID string, err error) error {
	m.Raise(model.SeverityWarn, sourceID, "writeback failed")
	return &model.WritebackError{ID: sourceID, Cause: err}
}

func (m *Manager) Reconcile(snapshots []model.SourceSnapshot) {
	for _, snap := range firstSnapshots(snapshots) {
		m.clearRestored(snap)
	}
}

func (m *Manager) clearRestored(snap model.SourceSnapshot) {
	if m.shouldClear(snap) {
		m.Clear(snap.ID)
	}
}

func (m *Manager) shouldClear(snap model.SourceSnapshot) bool {
	return snap.State == model.SourceRestored
}

func firstSnapshots(snapshots []model.SourceSnapshot) []model.SourceSnapshot {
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
