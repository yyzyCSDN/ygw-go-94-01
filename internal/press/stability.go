package press

import (
	"context"
	"time"
)

func (m *Monitor) Below(maxPressure float64) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current.OK && m.current.Pressure <= maxPressure
}

func (m *Monitor) WaitBelow(ctx context.Context, maxPressure float64) error {
	for {
		if m.Below(maxPressure) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}
