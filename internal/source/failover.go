package source

import (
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

func (m *Manager) Failover(current string, candidates []string) (string, error) {
	if m.CurrentState(current) != model.SourceFailing {
		return current, nil
	}
	for _, candidate := range candidates {
		if candidate == current {
			continue
		}
		if err := m.SwitchToBackup(candidate); err != nil {
			continue
		}
		return candidate, nil
	}
	return current, nil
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
