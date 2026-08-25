package main

import (
	"net/http"
)

func (s *service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/v1/health", s.handleHealthReport)
	mux.HandleFunc("GET /api/v1/version", s.handleVersion)
	mux.HandleFunc("GET /api/v1/oxy", s.handleOxy)
	mux.HandleFunc("POST /api/v1/oxy/supply", s.handleOxySupply)
	mux.HandleFunc("POST /api/v1/oxy/restore", s.handleOxyRestore)
	mux.HandleFunc("GET /api/v1/source", s.handleSource)
	mux.HandleFunc("POST /api/v1/source/switch", s.handleSourceSwitch)
	mux.HandleFunc("POST /api/v1/source/manual", s.handleSourceManual)
	mux.HandleFunc("POST /api/v1/source/recover", s.handleSourceRecover)
	mux.HandleFunc("GET /api/v1/vacuum", s.handleVacuum)
	mux.HandleFunc("POST /api/v1/vacuum/start", s.handleVacuumStart)
	mux.HandleFunc("POST /api/v1/vacuum/stop", s.handleVacuumStop)
	mux.HandleFunc("GET /api/v1/press", s.handlePress)
	mux.HandleFunc("POST /api/v1/press/telemetry", s.handleTelemetry)
	mux.HandleFunc("GET /api/v1/press/history", s.handlePressHistory)
	mux.HandleFunc("GET /api/v1/press/sensors", s.handleSensors)
	mux.HandleFunc("GET /api/v1/zone", s.handleZone)
	mux.HandleFunc("POST /api/v1/zone/pressure", s.handleZonePressure)
	mux.HandleFunc("POST /api/v1/zone/isolate", s.handleZoneIsolate)
	mux.HandleFunc("POST /api/v1/zone/unisolate", s.handleZoneUnisolate)
	mux.HandleFunc("POST /api/v1/source/failover", s.handleSourceFailover)
	mux.HandleFunc("GET /api/v1/alarm", s.handleAlarm)
	mux.HandleFunc("GET /api/v1/alarm/policy", s.handleAlarmPolicy)
	mux.HandleFunc("GET /api/v1/record", s.handleRecord)
	mux.HandleFunc("POST /api/v1/record/rotate", s.handleRecordRotate)
	mux.HandleFunc("GET /api/v1/record/summary", s.handleRecordSummary)
	mux.HandleFunc("POST /api/v1/oxy/monitor", s.handleOxyMonitor)
	mux.HandleFunc("GET /api/v1/source/metrics", s.handleSourceMetrics)
	mux.HandleFunc("GET /api/v1/press/calibration", s.handleCalibration)
	return mux
}

func (s *service) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/console.html")
}
