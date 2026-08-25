package alarm

import (
	"medicalgas/internal/model"
)

type EscalationPolicy struct {
	WarnThreshold  int
	FatalThreshold int
}

func (m *Manager) ShouldEscalate(sourceID string, policy EscalationPolicy) bool {
	count := 0
	for _, entry := range m.BySeverity(model.SeverityWarn) {
		if entry.SourceID == sourceID {
			count++
		}
	}
	return count >= policy.FatalThreshold
}

func (m *Manager) EscalateAll(sourceID string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for index := range m.entries {
		if m.entries[index].SourceID == sourceID && m.entries[index].Severity == model.SeverityWarn {
			m.entries[index].Severity = model.SeverityFatal
			count++
		}
	}
	return count
}
