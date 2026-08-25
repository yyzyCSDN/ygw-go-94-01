package source

import (
	"errors"
	"testing"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
	"medicalgas/internal/press"
)

type failingActivator struct{}

func (failingActivator) Activate(id string) error { return errors.New("activate failed") }
func (failingActivator) Deactivate(id string) error { return nil }

func TestSwitchErrorNotSwallowed(t *testing.T) {
	am := alarm.NewManager()
	pm := press.NewMonitor()
	m := NewManager(failingActivator{}, am, pm)
	if err := m.Register("backup"); err != nil {
		t.Fatal(err)
	}
	err := m.SwitchToBackup("backup")
	if err == nil {
		t.Fatalf("switch error should not be swallowed")
	}
	if m.CurrentState("backup") == model.SourceBackup {
		t.Fatalf("state should not be backup on failure")
	}
	if am.Count() == 0 {
		t.Fatalf("alarm should be raised on switch failure")
	}
}
