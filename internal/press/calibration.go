package press

import (
	"medicalgas/internal/model"
)

type Calibration struct {
	Offset  float64
	Scale   float64
	Applied bool
}

func NewCalibration(offset float64, scale float64) *Calibration {
	return &Calibration{Offset: offset, Scale: scale}
}

func (c *Calibration) Apply(r model.Reading) model.Reading {
	c.Applied = true
	return model.Reading{
		Pressure: r.Pressure*c.Scale + c.Offset,
		Flow:     r.Flow,
		OK:       r.OK,
	}
}

func (m *Monitor) Deviation(expected float64) float64 {
	current := m.Current()
	if !current.OK {
		return 0
	}
	return current.Pressure - expected
}

func (m *Monitor) InRange(min, max float64) bool {
	current := m.Current()
	return current.OK && current.Pressure >= min && current.Pressure <= max
}
