package oxy

import (
	"testing"
	"time"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
	"medicalgas/internal/press"
	"medicalgas/internal/record"
	"medicalgas/internal/source"
	"medicalgas/internal/zone"
)

type okActivator struct{}

func (okActivator) Activate(id string) error { return nil }
func (okActivator) Deactivate(id string) error { return nil }

func TestOxyWaitTimeoutHandled(t *testing.T) {
	am := alarm.NewManager()
	pm := press.NewMonitor()
	sm := source.NewManager(okActivator{}, am, pm)
	if err := sm.Register("primary"); err != nil {
		t.Fatal(err)
	}
	zm := zone.NewManager(sm)
	rc := record.NewRecorder(t.TempDir())
	fc := press.NewFlowController(80)
	c := NewController(sm, zm, am, pm, rc, fc, 50*time.Millisecond)
	c.SetActiveSource("primary")
	if err := sm.MarkFailing("primary"); err != nil {
		t.Fatal(err)
	}
	err := c.Restore()
	if err == nil {
		t.Fatalf("restore should fail on timeout")
	}
	if c.State() == model.SupplySupplying {
		t.Fatalf("restore should not mark supplying on timeout")
	}
}
