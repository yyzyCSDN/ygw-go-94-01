package vacuum

import (
	"testing"
	"time"

	"medicalgas/internal/model"
	"medicalgas/internal/press"
)

func TestVacuumTimeoutRecovers(t *testing.T) {
	pm := press.NewMonitor()
	pump := NewPump(-40)
	c := NewController(pm, pump, -30, 50*time.Millisecond)
	done := make(chan error, 1)
	go func() { done <- c.Start() }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatalf("vacuum start should return timeout error")
		}
		if c.State() != model.VacuumIdle {
			t.Fatalf("vacuum should roll back to idle after timeout")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("vacuum start did not return: timeout not applied")
	}
}
