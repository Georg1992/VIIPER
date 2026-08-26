package usb

import (
	"context"
	"sync"
	"time"
)

// interruptPacer serializes interrupt-IN URBs per endpoint and spaces
// completions by at least bInterval. usbip-win2 queues many IN URBs at
// once; without a per-endpoint lock they all finish together and the
// host refills the queue in a CPU spike.
type interruptPacer struct {
	mu     sync.Mutex
	next   map[uint32]time.Time
	epLock map[uint32]*sync.Mutex
}

func newInterruptPacer() *interruptPacer {
	return &interruptPacer{
		next:   make(map[uint32]time.Time),
		epLock: make(map[uint32]*sync.Mutex),
	}
}

func (p *interruptPacer) acquire(ep uint32) *sync.Mutex {
	p.mu.Lock()
	m := p.epLock[ep]
	if m == nil {
		m = &sync.Mutex{}
		p.epLock[ep] = m
	}
	p.mu.Unlock()
	m.Lock()
	return m
}

// wait blocks until this endpoint's cooldown from the previous completion
// has elapsed. Returns false if ctx is cancelled first.
func (p *interruptPacer) wait(ctx context.Context, ep uint32, interval time.Duration) bool {
	if ctx.Err() != nil {
		return false
	}
	if interval <= 0 {
		return true
	}

	p.mu.Lock()
	due := p.next[ep]
	p.mu.Unlock()
	wait := time.Until(due)
	if wait <= 0 {
		return true
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}

func (p *interruptPacer) done(ep uint32, cooldown time.Duration) {
	p.mu.Lock()
	p.next[ep] = time.Now().Add(cooldown)
	p.mu.Unlock()
}
