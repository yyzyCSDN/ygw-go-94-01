package alarm

import (
	"medicalgas/internal/model"
)

func (m *Manager) NotifySwitchFailure(sourceID string, err error) {
	m.Raise(model.SeverityFatal, sourceID, "source switch failed")
}

func (m *Manager) NotifySwitchSuccess(sourceID string) {
	m.Raise(model.SeverityInfo, sourceID, "source switched")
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
