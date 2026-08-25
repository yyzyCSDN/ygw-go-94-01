package source

import (
	"medicalgas/internal/model"
)

// SwitchToBackup activates the backup source identified by id.
//
// On failure the activation error is wrapped into a model.SwitchFailureError
// and propagated to the caller; the source state is NOT advanced to
// SourceBackup, so the panel never reports a switch that did not happen and
// the supply is not silently left broken.
//
// The call is idempotent and safe to retry: nothing is mutated before the
// physical activation succeeds, so a failed attempt leaves the source exactly
// as it was and the caller (or an operator) may retry without first undoing a
// half-applied transition.
func (m *Manager) SwitchToBackup(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	st := m.states[id]
	if st == nil {
		return &model.NotRegisteredError{ID: id}
	}

	// Already on backup: nothing to do, and reporting success here is correct
	// because the device is already the active supply.
	if st.State == model.SourceBackup {
		return nil
	}

	if err := m.activator.Activate(id); err != nil {
		// Surface the failure and raise an alarm, but do NOT touch st.State:
		// leaving it untouched keeps the panel honest and lets the caller retry.
		if m.alarms != nil {
			m.alarms.NotifySwitchFailure(id, err)
		}
		return &model.SwitchFailureError{ID: id, Cause: err}
	}

	m.revision++
	st.State = model.SourceBackup
	st.Revision = m.revision
	return nil
}
