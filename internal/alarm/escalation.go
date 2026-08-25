package alarm

import (
	"medicalgas/internal/model"
)

func (m *Manager) NotifySwitchFailure(sourceID string, err error) {
	msg := "source switch failed"
	if err != nil {
		msg = "source switch failed: " + err.Error()
	}
	m.Raise(model.SeverityFatal, sourceID, msg)
}

func (m *Manager) NotifyPressureLow(sourceID string, pressure float64) {
	m.Raise(model.SeverityWarn, sourceID, "source pressure low")
}

func (m *Manager) NotifyRestore(sourceID string) {
	m.Raise(model.SeverityInfo, sourceID, "source restored")
}

func (m *Manager) NotifyRestoreFailure(sourceID string, err error) {
	m.Raise(model.SeverityWarn, sourceID, "source restore failed")
}
