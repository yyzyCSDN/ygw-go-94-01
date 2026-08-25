package zone

func (m *Manager) Isolate(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if z, ok := m.zones[id]; ok {
		z.Active = false
	}
}

func (m *Manager) Unisolate(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if z, ok := m.zones[id]; ok {
		z.Active = true
	}
}

func (m *Manager) Isolated() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0)
	for id, z := range m.zones {
		if !z.Active {
			out = append(out, id)
		}
	}
	return out
}
