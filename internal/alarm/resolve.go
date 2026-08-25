package alarm

type Resolved struct {
	SourceID string
	Count    int
}

func (m *Manager) Resolve(sourceID string) Resolved {
	m.mu.Lock()
	defer m.mu.Unlock()
	removed := 0
	kept := m.entries[:0]
	for _, entry := range m.entries {
		if entry.SourceID == sourceID {
			removed++
			continue
		}
		kept = append(kept, entry)
	}
	m.entries = kept
	return Resolved{SourceID: sourceID, Count: removed}
}
