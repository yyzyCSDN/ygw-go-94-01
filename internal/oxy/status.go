package oxy

import (
	"medicalgas/internal/model"
)

type SupplyStatus struct {
	State        model.SupplyState
	ActiveSource string
	Sequence     int64
	Manual       bool
	ZoneCount    int
	FlowCurrent  float64
	FlowLimit    float64
}

func (c *Controller) Status() SupplyStatus {
	c.mu.Lock()
	state := c.state
	sourceID := c.activeSourceID
	seq := c.seq
	manual := c.sources.IsManual()
	c.mu.Unlock()
	return SupplyStatus{
		State:        state,
		ActiveSource: sourceID,
		Sequence:     seq,
		Manual:       manual,
		ZoneCount:    c.zones.ZoneCount(),
		FlowCurrent:  c.flow.Current(),
		FlowLimit:    c.flow.Limit(),
	}
}
