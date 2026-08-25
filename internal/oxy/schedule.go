package oxy

import (
	"medicalgas/internal/zone"
)

func (c *Controller) ReconcileZones() ([]string, error) {
	sourceID := c.ActiveSourceID()
	stale := c.zones.StaleZones(sourceID)
	if len(stale) == 0 {
		return nil, nil
	}
	c.mu.Lock()
	c.seq++
	seq := c.seq
	c.mu.Unlock()
	if err := c.zones.Redispatch(seq, sourceID); err != nil {
		return nil, err
	}
	return stale, nil
}

func (c *Controller) ValidateZones(sourceID string) {
	c.zones.Validate(sourceID)
}

func (c *Controller) BuildDispatchPlan() zone.DispatchPlan {
	return c.zones.BuildPlan(c.ActiveSourceID())
}

func (c *Controller) ApplyDispatchPlan(plan zone.DispatchPlan) error {
	return c.zones.ApplyPlan(plan)
}
