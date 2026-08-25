package vacuum

import (
	"context"
	"errors"
	"sync"
	"time"

	"medicalgas/internal/model"
	"medicalgas/internal/press"
)

type Controller struct {
	mu               sync.Mutex
	state            model.VacuumState
	press            *press.Monitor
	pump             *Pump
	maxPressure      float64
	stabilityTimeout time.Duration
}

func NewController(pressMon *press.Monitor, pump *Pump, maxPressure float64, stabilityTimeout time.Duration) *Controller {
	return &Controller{
		state:            model.VacuumIdle,
		press:            pressMon,
		pump:             pump,
		maxPressure:      maxPressure,
		stabilityTimeout: stabilityTimeout,
	}
}

func (c *Controller) State() model.VacuumState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *Controller) Start() error {
	c.mu.Lock()
	if c.state == model.VacuumDrawing {
		c.mu.Unlock()
		return errors.New("vacuum already drawing")
	}
	if c.state == model.VacuumStable {
		c.mu.Unlock()
		return nil
	}
	c.state = model.VacuumDrawing
	c.pump.Start()
	timeout := c.stabilityTimeout
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := c.waitStable(ctx); err != nil {
		c.rollback()
		return err
	}

	c.mu.Lock()
	c.state = model.VacuumStable
	c.mu.Unlock()
	return nil
}

func (c *Controller) waitStable(ctx context.Context) error {
	return c.press.WaitBelow(ctx, c.maxPressure)
}

func (c *Controller) rollback() {
	c.mu.Lock()
	c.state = model.VacuumIdle
	c.pump.Stop()
	c.mu.Unlock()
}

func (c *Controller) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state = model.VacuumIdle
	c.pump.Stop()
}

func (c *Controller) Pump() *Pump {
	return c.pump
}
