package vacuum

import (
	"time"
)

type DutyCycle struct {
	onDuration  time.Duration
	offDuration time.Duration
}

func NewDutyCycle(on, off time.Duration) *DutyCycle {
	return &DutyCycle{onDuration: on, offDuration: off}
}

func (d *DutyCycle) OnDuration() time.Duration {
	return d.onDuration
}

func (d *DutyCycle) OffDuration() time.Duration {
	return d.offDuration
}

func (d *DutyCycle) Ratio() float64 {
	total := d.onDuration + d.offDuration
	if total <= 0 {
		return 0
	}
	return float64(d.onDuration) / float64(total)
}
