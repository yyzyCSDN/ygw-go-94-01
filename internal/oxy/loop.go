package oxy

import (
	"context"
	"time"

	"medicalgas/internal/model"
)

func (c *Controller) MonitorOnce(threshold float64) error {
	reading := c.press.Current()
	if !reading.OK {
		return nil
	}
	for _, z := range c.zones.Zones() {
		c.sources.CachePressure(z.ID, z.Pressure)
	}
	if reading.Pressure < threshold {
		if err := c.HandleLowPressure(threshold); err != nil {
			return err
		}
	}
	_, err := c.ReconcileZones()
	return err
}

func (c *Controller) RunMonitor(ctx context.Context, interval time.Duration, threshold float64) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = c.MonitorOnce(threshold)
		}
	}
}

func (c *Controller) Healthy(threshold float64) bool {
	reading := c.press.Current()
	if !reading.OK {
		return false
	}
	return reading.Pressure >= threshold && c.State() != model.SupplyLow
}
