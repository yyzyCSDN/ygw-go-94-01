package zone

func (m *Manager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, z := range m.zones {
		if z.Active {
			count++
		}
	}
	return count
}

func (m *Manager) TotalPressure() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	var sum float64
	for _, z := range m.zones {
		if z.Active {
			sum += z.Pressure
		}
	}
	return sum
}

func (m *Manager) AllocateFlow(total float64) map[string]float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	active := make([]string, 0, len(m.zones))
	for id, z := range m.zones {
		if z.Active {
			active = append(active, id)
		}
	}
	out := make(map[string]float64, len(active))
	if len(active) == 0 {
		return out
	}
	share := total / float64(len(active))
	for _, id := range active {
		out[id] = share
	}
	return out
}
