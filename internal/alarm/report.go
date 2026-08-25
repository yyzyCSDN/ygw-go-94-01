package alarm

func (m *Manager) Report() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.entries))
	for _, entry := range m.entries {
		out = append(out, string(entry.Severity)+" "+entry.SourceID+" "+entry.Message)
	}
	return out
}
