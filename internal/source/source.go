package source

import (
	"errors"
	"sync"

	"medicalgas/internal/alarm"
	"medicalgas/internal/model"
	"medicalgas/internal/press"
)

type Activator interface {
	Activate(id string) error
	Deactivate(id string) error
}

type Manager struct {
	mu        sync.Mutex
	states    map[string]*model.SourceStatus
	switching map[string]bool
	revision  int64
	activator Activator
	alarms    *alarm.Manager
	press     *press.Monitor
	cache     map[string]float64
	cacheRev  map[string]int64
	manual    bool
	manualSource string
	manualRevision int64
}

func NewManager(activator Activator, alarms *alarm.Manager, pressMon *press.Monitor) *Manager {
	return &Manager{
		states:    make(map[string]*model.SourceStatus),
		switching: make(map[string]bool),
		activator: activator,
		alarms:    alarms,
		press:     pressMon,
		cache:     make(map[string]float64),
		cacheRev:  make(map[string]int64),
	}
}

func (m *Manager) Register(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.states[id]; exists {
		return nil
	}
	m.states[id] = &model.SourceStatus{ID: id, State: model.SourcePrimary, Registered: true}
	return nil
}

func (m *Manager) Status(id string) model.SourceStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.states[id]
	if !ok || st == nil {
		// Unregistered source: return an explicit not-found status instead of
		// dereferencing a nil pointer. Callers check Registered to skip safely.
		return model.SourceStatus{ID: id, State: model.SourceUnknown, Registered: false}
	}
	return *st
}

func (m *Manager) CurrentState(id string) model.SourceState {
	return m.Status(id).State
}

func (m *Manager) MarkFailing(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.states[id]
	if st == nil {
		return &model.NotRegisteredError{ID: id}
	}
	m.revision++
	st.State = model.SourceFailing
	st.Revision = m.revision
	return nil
}

func (m *Manager) MarkRestored(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.states[id]
	if st == nil {
		return &model.NotRegisteredError{ID: id}
	}
	if m.switching[id] {
		return &model.WritebackError{ID: id, Cause: errors.New("source is switching")}
	}
	if st.State == model.SourceRestored {
		return nil
	}
	return m.transitionRestored(st)
}

func (m *Manager) transitionRestored(st *model.SourceStatus) error {
	m.revision++
	st.State = model.SourceRestored
	st.Revision = m.revision
	return nil
}

func (m *Manager) SetManual(on bool) {
	m.mu.Lock()
	m.manual = on
	m.manualRevision++
	m.mu.Unlock()
}

func (m *Manager) SetManualSource(id string) {
	m.mu.Lock()
	m.manualSource = id
	m.manualRevision++
	m.mu.Unlock()
}

func (m *Manager) IsManual() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.manual
}

func (m *Manager) ManualRevision() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.manualRevision
}

func (m *Manager) ManualOverride() model.ManualOverride {
	m.mu.Lock()
	defer m.mu.Unlock()
	return model.ManualOverride{Active: m.manual, Revision: m.manualRevision, Source: m.manualSource}
}

func (m *Manager) ManualSource() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.manualSource
}

func (m *Manager) ManualSourceValid() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.manualSource == "" {
		return false
	}
	st, ok := m.states[m.manualSource]
	if !ok {
		return false
	}
	return st.Registered
}
