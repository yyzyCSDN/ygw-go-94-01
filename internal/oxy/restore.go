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
	if err := c.sources.WaitRestored(ctx, sourceID); err != nil {
		c.alarms.NotifyRestoreFailure(sourceID, err)
		return err
	}
	return c.markRestored(sourceID)
}

func (c *Controller) markRestored(sourceID string) error {
	c.mu.Lock()
	c.state = model.SupplySupplying
	c.mu.Unlock()
	c.alarms.NotifyRestore(sourceID)
	return nil
}
