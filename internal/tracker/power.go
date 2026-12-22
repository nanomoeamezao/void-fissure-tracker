package tracker

import (
	"context"
	"sync"
)

type Signal uint8

const (
	Suspend Signal = iota
	AutomaticResume
	InteractiveResume
	Unlock
	Open
)

type gate struct {
	mu       sync.Mutex
	epoch    uint64
	paused   bool
	stop     context.CancelFunc
	changed  chan struct{}
	counter  func() (uint64, bool)
	slept    uint64
	measured bool
}

func (c *Controller) Power(s Signal) {
	p := &c.power
	p.mu.Lock()
	defer p.mu.Unlock()
	p.detectSleep()
	p.setPaused(s == Suspend || s == AutomaticResume)
}
func (p *gate) detectSleep() {
	if p.counter == nil {
		return
	}
	value, ok := p.counter()
	if !ok {
		return
	}
	if p.measured && value != p.slept {
		p.setPaused(true)
	}
	p.slept, p.measured = value, true
}
func (p *gate) setPaused(pause bool) {
	if pause == p.paused {
		return
	}
	p.paused = pause
	p.epoch++
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
	select {
	case p.changed <- struct{}{}:
	default:
	}
}
func (p *gate) status() (uint64, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.detectSleep()
	return p.epoch, p.paused
}
func (p *gate) active(epoch uint64, ctx context.Context) bool {
	current, paused := p.status()
	return !paused && current == epoch && ctx != nil && ctx.Err() == nil
}
func (p *gate) session(parent context.Context) (context.Context, uint64, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.detectSleep()
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
	if p.paused {
		return nil, p.epoch, true
	}
	ctx, cancel := context.WithCancel(parent)
	p.stop = cancel
	return ctx, p.epoch, false
}
