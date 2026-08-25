package model

type SupplyState string

const (
	SupplyIdle      SupplyState = "idle"
	SupplySupplying SupplyState = "supplying"
	SupplyLow       SupplyState = "low"
	SupplySwitching SupplyState = "switching"
)

type SourceState string

const (
	SourcePrimary  SourceState = "primary"
	SourceFailing  SourceState = "failing"
	SourceBackup   SourceState = "backup"
	SourceRestored SourceState = "restored"
	SourceUnknown  SourceState = "unknown"
)

type VacuumState string

const (
	VacuumIdle    VacuumState = "idle"
	VacuumDrawing VacuumState = "drawing"
	VacuumStable  VacuumState = "stable"
)

type Severity string

const (
	SeverityInfo  Severity = "info"
	SeverityWarn  Severity = "warn"
	SeverityFatal Severity = "fatal"
)

type Reading struct {
	Pressure float64
	Flow     float64
	OK       bool
}

type SourceStatus struct {
	ID         string
	State      SourceState
	Pressure   float64
	Flow       float64
	Manual     bool
	Registered bool
	Revision   int64
}

type SourceSnapshot struct {
	ID       string
	State    SourceState
	Manual   bool
	Revision int64
}

type AlarmEntry struct {
	Severity Severity
	SourceID string
	Message  string
}

type ZoneSupply struct {
	ID        string
	SourceID  string
	Pressure  float64
	Active    bool
	Sequence  int64
	Validated bool
}

type ManualOverride struct {
	Active   bool
	Revision int64
	Source   string
}
