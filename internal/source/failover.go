package source

import (
	"errors"

	"medicalgas/internal/model"
)

func (m *Manager) Sources() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.states))
	for id := range m.states {
		out = append(out, id)
	}
	return out
}

func (m *Manager) HealthScore(id string) float64 {
	status := m.Status(id)
	if !status.Registered {
		return 0
	}
	switch status.State {
	case model.SourcePrimary, model.SourceRestored:
		return 100
	case model.SourceBackup:
		return 80
	case model.SourceFailing:
		return 20
	default:
		return 0
	}
}

// Failover moves the active supply from a failing source onto the first
// healthy candidate.
//
// Each candidate's switch failure is surfaced rather than swallowed: when no
// candidate can be activated, the last switch error is returned together with
// the unchanged active source so the caller can report the failure and retry
// (the same candidate, or a refreshed candidate list) without the panel ever
// claiming a switch happened.
func (m *Manager) Failover(current string, candidates []string) (string, error) {
	if m.CurrentState(current) != model.SourceFailing {
		return current, nil
	}
	var lastErr error
	for _, candidate := range candidates {
		if candidate == current {
			continue
		}
		if err := m.SwitchToBackup(candidate); err != nil {
			// Keep trying the remaining candidates, but remember the failure so
			// it can be reported if nobody succeeds — never return nil here.
			lastErr = err
			continue
		}
		return candidate, nil
	}
	if lastErr == nil {
		lastErr = errors.New("no failover candidate available")
	}
	return current, lastErr
}

func (m *Manager) FailingCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, st := range m.states {
		if st.State == model.SourceFailing {
			count++
		}
	}
	return count
}
