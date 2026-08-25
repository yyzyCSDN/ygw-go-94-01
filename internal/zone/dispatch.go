package zone

type DispatchPlan struct {
	SourceID string
	Sequence int64
	Zones    []string
}

func (m *Manager) BuildPlan(sourceID string) DispatchPlan {
	m.mu.Lock()
	defer m.mu.Unlock()
	plan := DispatchPlan{SourceID: sourceID, Sequence: m.seq + 1}
	for id, z := range m.zones {
		if z.Active {
			plan.Zones = append(plan.Zones, id)
		}
	}
	return plan
}

func (m *Manager) ApplyPlan(plan DispatchPlan) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq = plan.Sequence
	for _, id := range plan.Zones {
		if z, ok := m.zones[id]; ok {
			z.SourceID = plan.SourceID
			z.Sequence = plan.Sequence
			z.Validated = false
		}
	}
	return nil
}
