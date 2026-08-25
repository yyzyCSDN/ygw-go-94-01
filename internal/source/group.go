package source

type Group struct {
	ID      string
	Members []string
}

func (m *Manager) BestCandidate(current string, candidates []string) string {
	best := ""
	bestScore := -1.0
	for _, candidate := range candidates {
		if candidate == current {
			continue
		}
		score := m.HealthScore(candidate)
		if score > bestScore {
			bestScore = score
			best = candidate
		}
	}
	return best
}

func (m *Manager) RegisterGroup(group Group) error {
	for _, id := range group.Members {
		if err := m.Register(id); err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) GroupHealthy(members []string) bool {
	for _, id := range members {
		if m.HealthScore(id) < 50 {
			return false
		}
	}
	return true
}
