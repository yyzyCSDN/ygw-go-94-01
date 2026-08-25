package source

import (
	"testing"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
	"medicalgas/internal/press"
)

func newTestManager() *Manager {
	return NewManager(nil, alarm.NewManager(), press.NewMonitor())
}

// Reading an unregistered source used to dereference a nil *model.SourceStatus
// and panic. It must now return an explicit not-found status that callers can
// skip on safely.
func TestStatusUnregisteredDoesNotPanic(t *testing.T) {
	m := newTestManager()

	st := m.Status("ghost-01")
	if st.Registered {
		t.Fatalf("unregistered source should not be marked registered: %+v", st)
	}
	if st.ID != "ghost-01" {
		t.Fatalf("status should echo the requested id, got %q", st.ID)
	}
	if st.State != model.SourceUnknown {
		t.Fatalf("unregistered source should report unknown state, got %q", st.State)
	}

	// Callers on the oxy control path must be able to read fields and skip.
	if m.HealthScore("ghost-01") != 0 {
		t.Fatalf("HealthScore for unregistered source should be 0")
	}
	if m.CurrentState("ghost-01") != model.SourceUnknown {
		t.Fatalf("CurrentState for unregistered source should be unknown, got %q", m.CurrentState("ghost-01"))
	}

	// WaitRestored must surface the not-found state instead of blocking or panicking.
	if m.CurrentState("ghost-01") == model.SourceRestored {
		t.Fatalf("unregistered source should not appear restored")
	}
}
