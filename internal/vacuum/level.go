package vacuum

import (
	"medicalgas/internal/model"
)

func StageFor(level float64) string {
	switch {
	case level <= -60:
		return "deep"
	case level <= -30:
		return "normal"
	case level <= -10:
		return "shallow"
	default:
		return "idle"
	}
}

func (c *Controller) Stage() string {
	return StageFor(c.pump.Level())
}

func (c *Controller) IsStable() bool {
	return c.State() == model.VacuumStable
}
