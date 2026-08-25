package press

import (
	"medicalgas/internal/model"
)

type History struct {
	max      int
	readings []model.Reading
}

func NewHistory(max int) *History {
	return &History{max: max}
}

func (h *History) Record(r model.Reading) {
	h.readings = append(h.readings, r)
	if len(h.readings) > h.max {
		h.readings = h.readings[len(h.readings)-h.max:]
	}
}

func (h *History) Len() int {
	return len(h.readings)
}

func (h *History) Last() (model.Reading, bool) {
	if len(h.readings) == 0 {
		return model.Reading{}, false
	}
	return h.readings[len(h.readings)-1], true
}

func (h *History) LastN(n int) []model.Reading {
	if n <= 0 || len(h.readings) == 0 {
		return nil
	}
	start := len(h.readings) - n
	if start < 0 {
		start = 0
	}
	out := make([]model.Reading, len(h.readings)-start)
	copy(out, h.readings[start:])
	return out
}

func (h *History) Average() float64 {
	if len(h.readings) == 0 {
		return 0
	}
	var sum float64
	for _, r := range h.readings {
		sum += r.Pressure
	}
	return sum / float64(len(h.readings))
}

func (h *History) Minimum() float64 {
	if len(h.readings) == 0 {
		return 0
	}
	min := h.readings[0].Pressure
	for _, r := range h.readings[1:] {
		if r.Pressure < min {
			min = r.Pressure
		}
	}
	return min
}

func (h *History) Maximum() float64 {
	if len(h.readings) == 0 {
		return 0
	}
	max := h.readings[0].Pressure
	for _, r := range h.readings[1:] {
		if r.Pressure > max {
			max = r.Pressure
		}
	}
	return max
}

func (h *History) Trend() string {
	if len(h.readings) < 2 {
		return "flat"
	}
	first := h.readings[0].Pressure
	last := h.readings[len(h.readings)-1].Pressure
	if last > first {
		return "rising"
	}
	if last < first {
		return "falling"
	}
	return "flat"
}
