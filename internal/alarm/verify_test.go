package alarm

import (
	"errors"
	"testing"

	"medicalgas/internal/model"
)

func TestRestoreWritebackErrorNotSwallowed(t *testing.T) {
	m := NewManager()
	m.Raise(model.SeverityFatal, "src1", "fault")
	m.SetWriteback(func(id string) error { return errors.New("writeback failed") })
	err := m.Recover("src1")
	if err == nil {
		t.Fatalf("writeback error should not be swallowed")
	}
	if !m.Has("src1") {
		t.Fatalf("alarm should remain when writeback fails")
	}
}
