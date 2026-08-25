package zone

func (m *Manager) LowPressureZones(threshold float64) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.zones))
	for id, z := range m.zones {
		if z.Active && z.Pressure < threshold {
			out = append(out, id)
		}
	}
	return out
}

func (m *Manager) StaleZones(sourceID string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.zones))
	for id, z := range m.zones {
		if z.Active && z.SourceID != sourceID {
			out = append(out, id)
		}
	}
	return out
}

func (m *Manager) Validate(sourceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, z := range m.zones {
		if z.SourceID == sourceID {
			z.Validated = true
		}
	}
}

func (m *Manager) ZoneCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.zones)
}
