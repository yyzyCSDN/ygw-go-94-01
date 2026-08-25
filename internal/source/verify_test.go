package source

import (
	"testing"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
	"medicalgas/internal/press"
)

type okActivator struct{}

func (okActivator) Activate(id string) error { return nil }
func (okActivator) Deactivate(id string) error { return nil }

func TestRecoveryUsesLatestSnapshot(t *testing.T) {
	am := alarm.NewManager()
	pm := press.NewMonitor()
	m := NewManager(okActivator{}, am, pm)
	if err := m.Register("src1"); err != nil {
		t.Fatal(err)
	}
	snaps := []model.SourceSnapshot{
		{ID: "src1", State: model.SourceFailing, Revision: 1},
		{ID: "src1", State: model.SourceRestored, Revision: 2},
	}
	if err := m.Recover(snaps); err != nil {
		t.Fatal(err)
	}
	if m.CurrentState("src1") != model.SourceRestored {
		t.Fatalf("recovery should use latest snapshot, got %v", m.CurrentState("src1"))
	}
}
