package main

import (
	"net/http"
)

type healthReport struct {
	OxyState      string
	ActiveSource  string
	VacuumState   string
	AlarmCount    int
	FatalCount    int
	ZoneCount     int
	HealthyZones  int
	RecordCount   int
	PressureOK    bool
	SourceFailing int
	Manual        bool
}

func (s *service) healthReport() healthReport {
	reading := s.press.Current()
	return healthReport{
		OxyState:      string(s.oxy.State()),
		ActiveSource:  s.oxy.ActiveSourceID(),
		VacuumState:   string(s.vacuum.State()),
		AlarmCount:    s.alarm.Count(),
		FatalCount:    s.alarm.FatalCount(),
		ZoneCount:     s.zone.ZoneCount(),
		HealthyZones:  s.zone.HealthyCount(20),
		RecordCount:   s.record.Count(),
		PressureOK:    reading.OK,
		SourceFailing: s.source.FailingCount(),
		Manual:        s.source.IsManual(),
	}
}

func (s *service) handleHealthReport(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.healthReport())
}
