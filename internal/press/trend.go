package press

import (
	"medicalgas/internal/model"
)

type TrendTracker struct {
	window    int
	readings  []model.Reading
	threshold float64
}

func NewTrendTracker(window int, threshold float64) *TrendTracker {
	return &TrendTracker{window: window, threshold: threshold}
}

func (t *TrendTracker) Observe(r model.Reading) {
	t.readings = append(t.readings, r)
	if len(t.readings) > t.window {
		t.readings = t.readings[len(t.readings)-t.window:]
	}
}

func (t *TrendTracker) Drop() float64 {
	if len(t.readings) < 2 {
		return 0
	}
	first := t.readings[0].Pressure
	last := t.readings[len(t.readings)-1].Pressure
	return first - last
}

func (t *TrendTracker) Dropping() bool {
	return t.Drop() >= t.threshold
}

func (t *TrendTracker) Len() int {
	return len(t.readings)
}
