package alarm

import (
	"medicalgas/internal/model"
)

func (m *Manager) ActiveCount() int {
	return m.Count()
}

func (m *Manager) BySeverity(sev model.Severity) []model.AlarmEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.AlarmEntry, 0)
	for _, entry := range m.entries {
		if entry.Severity == sev {
			out = append(out, entry)
		}
	}
	return out
}

func (m *Manager) FatalCount() int {
	return len(m.BySeverity(model.SeverityFatal))
}

func (m *Manager) Has(sourceID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, entry := range m.entries {
		if entry.SourceID == sourceID {
			return true
		}
	}
	return false
}

func (m *Manager) Deduplicate(sourceID string, sev model.Severity, msg string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, entry := range m.entries {
		if entry.SourceID == sourceID && entry.Message == msg {
			return false
		}
	}
	m.entries = append(m.entries, model.AlarmEntry{Severity: sev, SourceID: sourceID, Message: msg})
	return true
}
