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

func TestEmptySourceNoNilPanic(t *testing.T) {
	am := alarm.NewManager()
	pm := press.NewMonitor()
	m := NewManager(okActivator{}, am, pm)
	st := m.Status("not-registered")
	if st.Registered {
		t.Fatalf("unregistered source should not be registered")
	}
	if st.State != model.SourceUnknown {
		t.Fatalf("unregistered source should be unknown, got %v", st.State)
	}
}
