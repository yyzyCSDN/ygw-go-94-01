package zone

func (m *Manager) ZoneHealth(id string, minPressure float64) string {
	z := m.Zone(id)
	if !z.Active {
		return "isolated"
	}
	if z.Pressure < minPressure {
		return "low"
	}
	return "ok"
}

func (m *Manager) HealthSummary(minPressure float64) map[string]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]string, len(m.zones))
	for id, z := range m.zones {
		if !z.Active {
			out[id] = "isolated"
		} else if z.Pressure < minPressure {
			out[id] = "low"
		} else {
			out[id] = "ok"
		}
	}
	return out
}

func (m *Manager) HealthyCount(minPressure float64) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, z := range m.zones {
		if z.Active && z.Pressure >= minPressure {
			count++
		}
	}
	return count
}
