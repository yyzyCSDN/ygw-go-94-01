package oxy

import (
	"errors"
	"time"

	"medicalgas/internal/model"
	"medicalgas/internal/record"
)

func (c *Controller) Supply(sourceID string, flow float64) error {
	status := c.sources.Status(sourceID)
	if !status.Registered {
		return &model.NotRegisteredError{ID: sourceID}
	}
	if flow <= 0 {
		return errors.New("flow must be positive")
	}
	c.flow.SetCurrent(flow)
	c.mu.Lock()
	c.activeSourceID = sourceID
	c.state = model.SupplySupplying
	c.seq++
	seq := c.seq
	c.mu.Unlock()
	if err := c.zones.Redispatch(seq, sourceID); err != nil {
		return err
	}
	return c.rec.Write(record.Entry{Timestamp: time.Now().Unix(), SourceID: sourceID, Message: "supply"})
}

func (c *Controller) SwitchSupply(sourceID string) error {
	if err := c.sources.SwitchToBackup(sourceID); err != nil {
		return err
	}
	if err := c.dispatch(sourceID, model.SupplySwitching); err != nil {
		return err
	}
	c.mu.Lock()
	c.state = model.SupplySupplying
	c.mu.Unlock()
	return c.rec.Write(record.Entry{Timestamp: time.Now().Unix(), SourceID: sourceID, Message: "switch"})
}

func (c *Controller) dispatch(sourceID string, state model.SupplyState) error {
	sourceID = c.resolveDispatchSource(sourceID)
	c.mu.Lock()
	c.activeSourceID = sourceID
	c.state = state
	c.seq++
	seq := c.seq
	c.mu.Unlock()
	return c.zones.Redispatch(seq, sourceID)
}

func (c *Controller) resolveDispatchSource(sourceID string) string {
	if !c.sources.IsManual() {
		return sourceID
	}
	manual := c.sources.ManualSource()
	if manual == "" {
		return sourceID
	}
	if !c.sources.ManualSourceValid() {
		return sourceID
	}
	return manual
}

func (c *Controller) HandleLowPressure(threshold float64) error {
	if c.sources.IsManual() {
		return nil
	}
	low := c.zones.LowPressureZones(threshold)
	if len(low) == 0 {
		return nil
	}
	c.mu.Lock()
	c.state = model.SupplyLow
	activeID := c.activeSourceID
	c.mu.Unlock()
	if err := c.sources.MarkFailing(activeID); err != nil {
		return err
	}
	c.alarms.NotifyPressureLow(activeID, threshold)
	return c.rec.Write(record.Entry{Timestamp: time.Now().Unix(), SourceID: activeID, Message: "low pressure"})
}
