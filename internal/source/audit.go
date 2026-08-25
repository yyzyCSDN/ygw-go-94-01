package source

import (
	"medicalgas/internal/model"
)

type Audit struct {
	Sources map[string]model.SourceState
	Manual  bool
}

func (m *Manager) Audit() Audit {
	m.mu.Lock()
	defer m.mu.Unlock()
	sources := make(map[string]model.SourceState, len(m.states))
	for id, st := range m.states {
		sources[id] = st.State
	}
	return Audit{Sources: sources, Manual: m.manual}
}

func (m *Manager) StateCounts() map[model.SourceState]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	counts := make(map[model.SourceState]int)
	for _, st := range m.states {
		counts[st.State]++
	}
	return counts
}
