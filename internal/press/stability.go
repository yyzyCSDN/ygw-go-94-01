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
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if m.Below(maxPressure) {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
