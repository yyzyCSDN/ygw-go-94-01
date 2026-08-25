package oxy

import (
	"context"
	"errors"

	"medicalgas/internal/model"
)

func (c *Controller) Restore() error {
	sourceID := c.ActiveSourceID()
	if sourceID == "" {
		return errors.New("no active source")
	}
	c.mu.Lock()
	timeout := c.restoreTimeout
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_ = c.sources.WaitRestored(ctx, sourceID)
	c.mu.Lock()
	c.state = model.SupplySupplying
	c.mu.Unlock()
	c.alarms.NotifyRestore(sourceID)
	return nil
}
