package resilience

import (
	"stratos/internal/routing"
	"sync"
	"time"
)

type Pool struct {
	mu                  sync.Mutex
	Model               routing.Model
	Slots               chan struct{}
	Failures, Threshold int
	Until               time.Time
	Cooldown            time.Duration
	Probe               bool
}

func (p *Pool) Snapshot() routing.Model {
	p.mu.Lock()
	defer p.mu.Unlock()
	m := p.Model
	if p.Probe || time.Now().Before(p.Until) {
		m.State = "OPEN"
	} else if !p.Until.IsZero() {
		m.State = "HALF_OPEN"
	}
	return m
}
func (p *Pool) Start() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Probe || time.Now().Before(p.Until) {
		return false
	}
	select {
	case p.Slots <- struct{}{}:
		p.Probe = !p.Until.IsZero()
		return true
	default:
		return false
	}
}
func (p *Pool) End(ms float64, bad bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	<-p.Slots
	p.Probe = false
	m := &p.Model
	m.Calls++
	if m.Calls == 1 {
		m.Latency = ms
	} else {
		m.Latency = .8*m.Latency + .2*ms
	}
	m.Reliability *= .8
	if bad {
		m.Errors++
		p.Failures++
		if p.Failures >= p.Threshold {
			p.Until = time.Now().Add(p.Cooldown)
		}
	} else {
		m.Reliability += .2
		p.Failures = 0
		p.Until = time.Time{}
	}
}
func (p *Pool) Cancel() { p.mu.Lock(); defer p.mu.Unlock(); <-p.Slots; p.Probe = false }
