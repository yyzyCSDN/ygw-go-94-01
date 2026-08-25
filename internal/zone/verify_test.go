package zone

import (
	"testing"

	"medicalgas/internal/alarm"
	"medicalgas/internal/press"
	"medicalgas/internal/source"
)

type okActivator struct{}

func (okActivator) Activate(id string) error { return nil }
func (okActivator) Deactivate(id string) error { return nil }

func TestZoneCacheInvalidatedOnPress(t *testing.T) {
	am := alarm.NewManager()
	pm := press.NewMonitor()
	sm := source.NewManager(okActivator{}, am, pm)
	if err := sm.Register("primary"); err != nil {
		t.Fatal(err)
	}
	m := NewManager(sm)
	m.AddZone("ward1")
	sm.CachePressure("ward1", 0.8)
	m.UpdatePressure("ward1", 0.2)
	if _, ok := sm.CachedPressure("ward1"); ok {
		t.Fatalf("source cache should be invalidated after pressure update")
	}
}
