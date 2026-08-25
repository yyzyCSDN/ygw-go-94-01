package oxy

import (
	"sync"
	"time"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
	"medicalgas/internal/press"
	"medicalgas/internal/record"
	"medicalgas/internal/source"
	"medicalgas/internal/zone"
)

type Controller struct {
	mu             sync.Mutex
	state          model.SupplyState
	sources        *source.Manager
	zones          *zone.Manager
	alarms         *alarm.Manager
	press          *press.Monitor
	rec            *record.Recorder
	flow           *press.FlowController
	activeSourceID string
	seq            int64
	restoreTimeout time.Duration
}

func NewController(sources *source.Manager, zones *zone.Manager, alarms *alarm.Manager, pressMon *press.Monitor, rec *record.Recorder, flow *press.FlowController, restoreTimeout time.Duration) *Controller {
	return &Controller{
		state:          model.SupplyIdle,
		sources:        sources,
		zones:          zones,
		alarms:         alarms,
		press:          pressMon,
		rec:            rec,
		flow:           flow,
		restoreTimeout: restoreTimeout,
	}
}

func (c *Controller) State() model.SupplyState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *Controller) ActiveSourceID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.activeSourceID
}

func (c *Controller) Sequence() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.seq
}

func (c *Controller) SetActiveSource(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.activeSourceID = id
}
