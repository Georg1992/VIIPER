package mouse

import (
	"context"
	"testing"
	"time"

	"github.com/Alia5/VIIPER/usbip"
)

func TestHandleTransferReturnsIdleUntilUpdated(t *testing.T) {
	m, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	idleCtx, cancelIdle := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelIdle()
	got := m.HandleTransfer(idleCtx, 1, usbip.DirIn, nil)
	var idle InputState
	if string(got) != string(idle.BuildReport()) {
		t.Fatalf("idle report = %v, want %v", got, idle.BuildReport())
	}

	down := InputState{Buttons: BtnLeft}
	m.UpdateInputState(down)
	got = m.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	if string(got) != string(down.BuildReport()) {
		t.Fatalf("down report = %v, want %v", got, down.BuildReport())
	}

	m.UpdateInputState(InputState{})
	got = m.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	if string(got) != string(idle.BuildReport()) {
		t.Fatalf("up report = %v, want idle", got)
	}
}

func TestUpdateInputStateKeepsLatest(t *testing.T) {
	m, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	m.UpdateInputState(InputState{Buttons: BtnLeft})
	m.UpdateInputState(InputState{})
	got := m.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	var want InputState
	if string(got) != string(want.BuildReport()) {
		t.Fatalf("current report = %v, want idle", got)
	}
}

func TestHandleTransferReturnsCurrentWhenContextCanceled(t *testing.T) {
	m, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	down := InputState{Buttons: BtnLeft}
	m.UpdateInputState(down)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := m.HandleTransfer(ctx, 1, usbip.DirIn, nil)
	if string(got) != string(down.BuildReport()) {
		t.Fatal("canceled USB poll did not return the current mouse state")
	}
}

func TestHandleTransferWakesOnButtonWithoutKeepAlive(t *testing.T) {
	m, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	prime, cancelPrime := context.WithTimeout(context.Background(), 5*time.Millisecond)
	m.HandleTransfer(prime, 1, usbip.DirIn, nil)
	cancelPrime()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan []byte, 1)
	go func() {
		done <- m.HandleTransfer(ctx, 1, usbip.DirIn, nil)
	}()
	time.Sleep(10 * time.Millisecond)
	want := InputState{Buttons: BtnLeft}
	m.UpdateInputState(want)

	select {
	case got := <-done:
		if string(got) != string(want.BuildReport()) {
			t.Fatalf("report = %v, want %v", got, want.BuildReport())
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("IN did not complete when a button was set")
	}
}

func TestWaitPolledReturnsAfterHostIN(t *testing.T) {
	m, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	g := m.UpdateInputState(InputState{Buttons: BtnLeft})
	m.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	if err := m.WaitPolled(g, 50*time.Millisecond); err != nil {
		t.Fatalf("WaitPolled: %v", err)
	}
}

func TestWaitPolledTimesOutWithoutHostIN(t *testing.T) {
	m, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	g := m.UpdateInputState(InputState{Buttons: BtnLeft})
	if err := m.WaitPolled(g, 20*time.Millisecond); err == nil {
		t.Fatal("expected usb poll timeout")
	}
}
