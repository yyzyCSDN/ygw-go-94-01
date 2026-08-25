package press

import (
	"sync"

	"medicalgas/internal/model"
)

type SensorRegistry struct {
	mu      sync.Mutex
	sensors map[string]model.Reading
}

func NewSensorRegistry() *SensorRegistry {
	return &SensorRegistry{sensors: make(map[string]model.Reading)}
}

func (r *SensorRegistry) Set(id string, reading model.Reading) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sensors[id] = reading
}

func (r *SensorRegistry) Get(id string) (model.Reading, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	reading, ok := r.sensors[id]
	return reading, ok
}

func (r *SensorRegistry) All() map[string]model.Reading {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]model.Reading, len(r.sensors))
	for id, reading := range r.sensors {
		out[id] = reading
	}
	return out
}

func (r *SensorRegistry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.sensors)
}

func (r *SensorRegistry) IDs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.sensors))
	for id := range r.sensors {
		out = append(out, id)
	}
	return out
}
