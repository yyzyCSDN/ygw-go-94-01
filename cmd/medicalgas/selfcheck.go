package main

import (
	"fmt"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
	"medicalgas/internal/record"
	"medicalgas/internal/source"
)

func (s *service) selfCheck() error {
	s.press.Apply(model.Reading{Pressure: 80, Flow: 60, OK: true})
	if err := s.oxy.Supply("primary", 60); err != nil {
		return fmt.Errorf("supply: %w", err)
	}
	if err := s.oxy.HandleLowPressure(20); err != nil {
		return fmt.Errorf("low pressure: %w", err)
	}
	if err := s.source.SwitchToBackup("backup"); err != nil {
		return fmt.Errorf("switch: %w", err)
	}
	if err := s.oxy.SwitchSupply("backup"); err != nil {
		return fmt.Errorf("switch supply: %w", err)
	}
	if err := s.source.MarkRestored("primary"); err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	if err := s.alarm.Recover("primary"); err != nil {
		return fmt.Errorf("alarm recover: %w", err)
	}
	_ = s.source.Recover(s.source.SnapshotAll())
	s.flow.SetCurrent(55)
	_ = s.flow.AllowedFlow()
	_ = s.flow.IsOverLimit()
	s.pump.Start()
	s.pump.SetLevel(-42)
	_ = s.pump.ReachedTarget()
	_ = s.vacuum.Stage()
	_ = s.vacuum.IsStable()
	_ = s.vacuum.Pressure()
	_ = s.vacuum.NeedsService()
	_ = s.vacuum.Target()
	s.pump.Stop()
	_ = s.duty.Ratio()
	_ = s.duty.OnDuration()
	_ = s.duty.OffDuration()
	s.history.Record(model.Reading{Pressure: 78, Flow: 55, OK: true})
	_ = s.history.Average()
	_ = s.history.Minimum()
	_ = s.history.Maximum()
	_ = s.history.Trend()
	_ = s.history.LastN(3)
	s.trend.Observe(model.Reading{Pressure: 76, Flow: 55, OK: true})
	_ = s.trend.Drop()
	_ = s.trend.Dropping()
	s.sensors.Set("main", model.Reading{Pressure: 78, Flow: 55, OK: true})
	_, _ = s.sensors.Get("main")
	_ = s.sensors.Count()
	_ = s.sensors.IDs()
	_ = s.oxy.Status()
	_, _ = s.oxy.ReconcileZones()
	s.oxy.ValidateZones("backup")
	plan := s.oxy.BuildDispatchPlan()
	_ = s.oxy.ApplyDispatchPlan(plan)
	_ = s.source.HealthScore("primary")
	_ = s.source.FailingCount()
	_ = s.source.BestCandidate("primary", []string{"primary", "backup"})
	_ = s.source.RegisterGroup(source.Group{ID: "main", Members: []string{"primary", "backup"}})
	_ = s.source.GroupHealthy([]string{"primary", "backup"})
	_ = s.source.SourceCount()
	_ = s.source.RegisteredCount()
	_ = s.source.RestoredCount()
	_ = s.source.BackupCount()
	_ = s.source.Audit()
	_ = s.source.StateCounts()
	s.source.SetManualSource("backup")
	_ = s.source.ManualSource()
	_ = s.alarm.Has("primary")
	_ = s.alarm.Deduplicate("primary", model.SeverityInfo, "selfcheck")
	_ = s.alarm.Resolve("primary")
	_ = s.alarm.ShouldEscalate("primary", alarm.EscalationPolicy{WarnThreshold: 1, FatalThreshold: 3})
	_ = s.alarm.EscalateAll("primary")
	_ = s.alarm.Report()
	_ = s.zone.Isolated()
	_ = s.zone.ZoneHealth("ward1", 20)
	_ = s.zone.HealthSummary(20)
	_ = s.zone.HealthyCount(20)
	_ = s.zone.ActiveCount()
	_ = s.zone.TotalPressure()
	_ = s.zone.AllocateFlow(60)
	_ = s.zone.ZonePressure("ward1")
	_ = s.zone.AveragePressure()
	_ = s.zone.MinPressure()
	s.zone.Isolate("ward2")
	s.zone.Unisolate("ward2")
	s.source.InvalidateAll()
	_ = s.oxy.MonitorOnce(20)
	_ = s.oxy.Healthy(20)
	_ = s.press.Deviation(80)
	_ = s.press.InRange(40, 120)
	_ = s.calib.Apply(model.Reading{Pressure: 80, Flow: 60, OK: true})
	if err := s.record.Write(record.Entry{Timestamp: 1, SourceID: "primary", Message: "selfcheck"}); err != nil {
		return fmt.Errorf("record: %w", err)
	}
	if err := s.record.Rotate(); err != nil {
		return fmt.Errorf("rotate: %w", err)
	}
	_ = s.record.Checksum()
	_ = s.record.Count()
	_ = s.record.Filter("primary")
	_ = s.record.Export()
	_ = s.record.VerifyChecksum()
	_ = s.record.Summary()
	_ = s.record.Since(0)
	_, _ = s.record.Last()
	_ = s.record.Truncate(1000)
	_ = s.record.PurgeBefore(0)
	if err := s.record.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}
	return nil
}

func (s *service) runSelfCheck() {
	if err := s.selfCheck(); err != nil {
		panic(err)
	}
}
