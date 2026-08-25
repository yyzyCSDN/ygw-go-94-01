package vacuum

import (
	"sync"
)

type Pump struct {
	mu     sync.Mutex
	on     bool
	target float64
	level  float64
}

func NewPump(target float64) *Pump {
	return &Pump{target: target}
}

func (p *Pump) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.on = true
}

func (p *Pump) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.on = false
}

func (p *Pump) IsOn() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.on
}

func (p *Pump) SetLevel(level float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.level = level
}

func (p *Pump) Level() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.level
}

func (p *Pump) Target() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.target
}

func (p *Pump) ReachedTarget() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.level <= p.target
}
