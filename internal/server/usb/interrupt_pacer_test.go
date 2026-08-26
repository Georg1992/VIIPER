package usb

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestInterruptPacer_SerializesSameEndpoint(t *testing.T) {
	p := newInterruptPacer()
	interval := 20 * time.Millisecond

	start := time.Now()
	if !p.wait(context.Background(), 1, interval) {
		t.Fatal("first wait returned false")
	}
	p.done(1, interval)
	if !p.wait(context.Background(), 1, interval) {
		t.Fatal("second wait returned false")
	}
	if elapsed := time.Since(start); elapsed < interval {
		t.Fatalf("same-endpoint waits took %v, want at least %v", elapsed, interval)
	}
}

func TestInterruptPacer_AcquireSerializesCompletions(t *testing.T) {
	p := newInterruptPacer()
	interval := 25 * time.Millisecond
	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(2)
	worker := func() {
		defer wg.Done()
		m := p.acquire(1)
		defer m.Unlock()
		if !p.wait(context.Background(), 1, interval) {
			t.Error("wait returned false")
			return
		}
		p.done(1, interval)
	}
	go worker()
	go worker()
	wg.Wait()

	if elapsed := time.Since(start); elapsed < interval {
		t.Fatalf("acquire+done completions took %v, want at least %v", elapsed, interval)
	}
}

func TestInterruptPacer_DifferentEndpointsDoNotWait(t *testing.T) {
	p := newInterruptPacer()
	interval := 50 * time.Millisecond

	start := time.Now()
	if !p.wait(context.Background(), 1, interval) {
		t.Fatal("endpoint 1 wait returned false")
	}
	p.done(1, interval)
	if !p.wait(context.Background(), 2, interval) {
		t.Fatal("endpoint 2 wait returned false")
	}
	if elapsed := time.Since(start); elapsed >= interval {
		t.Fatalf("different endpoints serialized, took %v", elapsed)
	}
}

func TestInterruptPacer_ZeroIntervalDoesNotBlock(t *testing.T) {
	p := newInterruptPacer()
	start := time.Now()
	for i := 0; i < 100; i++ {
		if !p.wait(context.Background(), 1, 0) {
			t.Fatal("zero-interval wait returned false")
		}
		p.done(1, 0)
	}
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("zero interval blocked, took %v", elapsed)
	}
}

func TestInterruptPacer_Cancel(t *testing.T) {
	p := newInterruptPacer()
	ctx, cancel := context.WithCancel(context.Background())
	if !p.wait(ctx, 1, 20*time.Millisecond) {
		t.Fatal("first wait returned false")
	}
	p.done(1, 20*time.Millisecond)
	cancel()
	if p.wait(ctx, 1, 20*time.Millisecond) {
		t.Fatal("cancelled wait returned true")
	}
}
