package main

import (
	"sync"

	"medicalgas/internal/alarm"
	"medicalgas/internal/oxy"
	"medicalgas/internal/press"
	"medicalgas/internal/record"
	"medicalgas/internal/source"
	"medicalgas/internal/vacuum"
	"medicalgas/internal/zone"
	"time"
)

type deviceActivator struct {
	mu     sync.Mutex
	active map[string]bool
}

func newDeviceActivator() *deviceActivator {
	return &deviceActivator{active: make(map[string]bool)}
}

func (d *deviceActivator) Activate(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.active[id] = true
	return nil
}

func (d *deviceActivator) Deactivate(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.active, id)
	return nil
}

func (d *deviceActivator) IsActive(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.active[id]
}

type service struct {
	oxy     *oxy.Controller
	source  *source.Manager
	zone    *zone.Manager
	alarm   *alarm.Manager
	press   *press.Monitor
	vacuum  *vacuum.Controller
	record  *record.Recorder
	flow    *press.FlowController
	pump    *vacuum.Pump
	device  *deviceActivator
	history *press.History
	sensors *press.SensorRegistry
	duty    *vacuum.DutyCycle
	trend   *press.TrendTracker
	calib   *press.Calibration
}

func newService(dir string) *service {
	pressMon := press.NewMonitor()
	alarmMgr := alarm.NewManager()
	device := newDeviceActivator()
	sourceMgr := source.NewManager(device, alarmMgr, pressMon)
	zoneMgr := zone.NewManager(sourceMgr)
	flowCtrl := press.NewFlowController(80)
	rec := record.NewRecorder(dir)
	oxyCtrl := oxy.NewController(sourceMgr, zoneMgr, alarmMgr, pressMon, rec, flowCtrl, 8*time.Second)
	pump := vacuum.NewPump(-40)
	vacuumCtrl := vacuum.NewController(pressMon, pump, -30, 8*time.Second)
	history := press.NewHistory(200)
	sensors := press.NewSensorRegistry()
	duty := vacuum.NewDutyCycle(30*time.Second, 90*time.Second)
	trend := press.NewTrendTracker(10, 5)
	calib := press.NewCalibration(0, 1)
	alarmMgr.SetWriteback(sourceMgr.MarkRestored)
	_ = sourceMgr.Register("primary")
	_ = sourceMgr.Register("backup")
	oxyCtrl.SetActiveSource("primary")
	zoneMgr.AddZone("ward1")
	zoneMgr.AddZone("ward2")
	return &service{
		oxy: oxyCtrl, source: sourceMgr, zone: zoneMgr, alarm: alarmMgr,
		press: pressMon, vacuum: vacuumCtrl, record: rec, flow: flowCtrl,
		pump: pump, device: device, history: history, sensors: sensors, duty: duty, trend: trend, calib: calib,
	}
}
