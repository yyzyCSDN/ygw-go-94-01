package zone

func (m *Manager) ZonePressure(id string) float64 {
	return m.Zone(id).Pressure
}

func (m *Manager) AveragePressure() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	active := 0
	var sum float64
	for _, z := range m.zones {
		if z.Active {
			active++
			sum += z.Pressure
		}
	}
	if active == 0 {
		return 0
	}
	return sum / float64(active)
}

func (m *Manager) MinPressure() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	first := true
	min := 0.0
	for _, z := range m.zones {
		if !z.Active {
			continue
		}
		if first || z.Pressure < min {
			min = z.Pressure
			first = false
		}
	}
	return min
}
