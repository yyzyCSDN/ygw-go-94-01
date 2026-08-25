package main

import (
	"encoding/json"
	"net/http"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (s *service) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handleOxy(w http.ResponseWriter, r *http.Request) {
	status := s.oxy.Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"state":         string(status.State),
		"active_source": status.ActiveSource,
		"sequence":      status.Sequence,
		"manual":        status.Manual,
		"zone_count":    status.ZoneCount,
		"flow_current":  status.FlowCurrent,
		"flow_limit":    status.FlowLimit,
	})
}

type supplyRequest struct {
	SourceID string  `json:"source_id"`
	Flow     float64 `json:"flow"`
}

func (s *service) handleOxySupply(w http.ResponseWriter, r *http.Request) {
	var req supplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.oxy.Supply(req.SourceID, req.Flow); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handleOxyRestore(w http.ResponseWriter, r *http.Request) {
	if err := s.oxy.Restore(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handleSource(w http.ResponseWriter, r *http.Request) {
	ids := s.source.Sources()
	statuses := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		status := s.source.Status(id)
		statuses = append(statuses, map[string]any{
			"id":         id,
			"state":      string(status.State),
			"registered": status.Registered,
			"revision":   status.Revision,
			"device":     s.device.IsActive(id),
			"health":     s.source.HealthScore(id),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sources":       statuses,
		"manual":        s.source.IsManual(),
		"manual_revision": s.source.ManualRevision(),
		"manual_override": s.source.ManualOverride(),
		"failing_count": s.source.FailingCount(),
		"audit":         s.source.Audit(),
		"state_counts":  s.source.StateCounts(),
	})
}

type sourceRequest struct {
	SourceID string `json:"source_id"`
}

func (s *service) handleSourceSwitch(w http.ResponseWriter, r *http.Request) {
	var req sourceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.oxy.SwitchSupply(req.SourceID); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type manualRequest struct {
	Manual   bool   `json:"manual"`
	SourceID string `json:"source_id"`
}

func (s *service) handleSourceManual(w http.ResponseWriter, r *http.Request) {
	var req manualRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.source.SetManual(req.Manual)
	if req.SourceID != "" {
		s.source.SetManualSource(req.SourceID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"manual":        s.source.IsManual(),
		"manual_source": s.source.ManualSource(),
	})
}

func (s *service) handleSourceRecover(w http.ResponseWriter, r *http.Request) {
	snaps := s.source.SnapshotAll()
	if err := s.source.Recover(snaps); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"recovered": len(snaps)})
}

func (s *service) handleVacuum(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"state":       string(s.vacuum.State()),
		"pump_on":     s.pump.IsOn(),
		"level":       s.pump.Level(),
		"target":      s.pump.Target(),
		"stage":       s.vacuum.Stage(),
		"stable":      s.vacuum.IsStable(),
		"duty_ratio":  s.duty.Ratio(),
		"duty_on":     s.duty.OnDuration().String(),
		"duty_off":    s.duty.OffDuration().String(),
		"pressure":    s.vacuum.Pressure(),
		"needs_service": s.vacuum.NeedsService(),
		"target_set":  s.vacuum.Target(),
	})
}

func (s *service) handleVacuumStart(w http.ResponseWriter, r *http.Request) {
	if err := s.vacuum.Start(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handleVacuumStop(w http.ResponseWriter, r *http.Request) {
	s.vacuum.Stop()
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handlePress(w http.ResponseWriter, r *http.Request) {
	reading := s.press.Current()
	s.history.Record(reading)
	writeJSON(w, http.StatusOK, map[string]any{
		"pressure": reading.Pressure,
		"flow":     reading.Flow,
		"ok":       reading.OK,
		"revision": s.press.Revision(),
		"flow_limit": s.flow.Limit(),
		"flow_current": s.flow.Current(),
	})
}

type telemetryRequest struct {
	Pressure float64 `json:"pressure"`
	Flow     float64 `json:"flow"`
	OK       bool    `json:"ok"`
}

func (s *service) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	var req telemetryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.press.Apply(model.Reading{Pressure: req.Pressure, Flow: req.Flow, OK: req.OK})
	s.flow.SetCurrent(req.Flow)
	s.history.Record(model.Reading{Pressure: req.Pressure, Flow: req.Flow, OK: req.OK})
	s.sensors.Set("main", model.Reading{Pressure: req.Pressure, Flow: req.Flow, OK: req.OK})
	s.trend.Observe(model.Reading{Pressure: req.Pressure, Flow: req.Flow, OK: req.OK})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handleZone(w http.ResponseWriter, r *http.Request) {
	zones := s.zone.Zones()
	pressures := make(map[string]any, len(zones))
	revisions := make(map[string]any, len(zones))
	for _, z := range zones {
		if cached, ok := s.source.CachedPressure(z.ID); ok {
			pressures[z.ID] = cached
		} else {
			pressures[z.ID] = nil
		}
		revisions[z.ID] = s.source.CacheRevision(z.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"zones":         zones,
		"sequence":      s.zone.Sequence(),
		"health":        s.zone.HealthSummary(20),
		"healthy_count": s.zone.HealthyCount(20),
		"cached":        pressures,
		"cache_revisions": revisions,
		"average_pressure": s.zone.AveragePressure(),
		"min_pressure":     s.zone.MinPressure(),
	})
}

type zonePressureRequest struct {
	ZoneID   string  `json:"zone_id"`
	Pressure float64 `json:"pressure"`
}

func (s *service) handleZonePressure(w http.ResponseWriter, r *http.Request) {
	var req zonePressureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.zone.UpdatePressure(req.ZoneID, req.Pressure)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handleAlarm(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"entries":     s.alarm.Entries(),
		"count":       s.alarm.Count(),
		"fatal_count": s.alarm.FatalCount(),
		"report":      s.alarm.Report(),
	})
}

func (s *service) handleRecord(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"entries":     s.record.Recent(),
		"checksum":    s.record.Checksum(),
		"handles":     s.record.OpenHandles(),
		"count":       s.record.Count(),
		"export_size": len(s.record.Export()),
		"integrity":   s.record.VerifyChecksum(),
	})
}

func (s *service) handleRecordRotate(w http.ResponseWriter, r *http.Request) {
	if err := s.record.Rotate(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *service) handlePressHistory(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"readings": s.history.LastN(50),
		"len":      s.history.Len(),
		"average":  s.history.Average(),
		"minimum":  s.history.Minimum(),
		"maximum":  s.history.Maximum(),
		"trend":    s.history.Trend(),
		"drop":     s.trend.Drop(),
		"dropping": s.trend.Dropping(),
	})
}

func (s *service) handleSensors(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"sensors": s.sensors.All(),
		"count":   s.sensors.Count(),
		"ids":     s.sensors.IDs(),
	})
}

type zoneActionRequest struct {
	ZoneID string `json:"zone_id"`
}

func (s *service) handleZoneIsolate(w http.ResponseWriter, r *http.Request) {
	var req zoneActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.zone.Isolate(req.ZoneID)
	writeJSON(w, http.StatusOK, map[string]any{"isolated": s.zone.Isolated()})
}

func (s *service) handleZoneUnisolate(w http.ResponseWriter, r *http.Request) {
	var req zoneActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s.zone.Unisolate(req.ZoneID)
	writeJSON(w, http.StatusOK, map[string]any{"isolated": s.zone.Isolated()})
}

type failoverRequest struct {
	Current     string   `json:"current"`
	Candidates  []string `json:"candidates"`
}

func (s *service) handleSourceFailover(w http.ResponseWriter, r *http.Request) {
	var req failoverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	active, err := s.source.Failover(req.Current, req.Candidates)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"active": active})
}

func (s *service) handleAlarmPolicy(w http.ResponseWriter, r *http.Request) {
	policy := alarm.EscalationPolicy{WarnThreshold: 1, FatalThreshold: 3}
	writeJSON(w, http.StatusOK, map[string]any{
		"should_escalate": s.alarm.ShouldEscalate("primary", policy),
		"warn_threshold":  policy.WarnThreshold,
		"fatal_threshold": policy.FatalThreshold,
	})
}

func (s *service) handleRecordSummary(w http.ResponseWriter, r *http.Request) {
	summary := s.record.Summary()
	writeJSON(w, http.StatusOK, map[string]any{
		"total":   summary.Total,
		"sources": summary.Sources,
	})
}

type monitorRequest struct {
	Threshold float64 `json:"threshold"`
}

func (s *service) handleOxyMonitor(w http.ResponseWriter, r *http.Request) {
	var req monitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := s.oxy.MonitorOnce(req.Threshold); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"healthy": s.oxy.Healthy(req.Threshold)})
}

func (s *service) handleSourceMetrics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"count":     s.source.SourceCount(),
		"registered": s.source.RegisteredCount(),
		"restored":  s.source.RestoredCount(),
		"backup":    s.source.BackupCount(),
	})
}

func (s *service) handleCalibration(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"deviation": s.press.Deviation(80),
		"in_range":  s.press.InRange(40, 120),
		"applied":   s.calib.Applied,
	})
}
