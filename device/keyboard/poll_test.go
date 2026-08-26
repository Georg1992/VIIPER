package keyboard

import (
	"context"
	"testing"
	"time"

	"github.com/Alia5/VIIPER/usbip"
)

func TestHandleTransferReturnsIdleUntilUpdated(t *testing.T) {
	k, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	idleCtx, cancelIdle := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelIdle()
	got := k.HandleTransfer(idleCtx, 1, usbip.DirIn, nil)
	var idle InputState
	if string(got) != string(idle.BuildReport()) {
		t.Fatalf("idle report = %v, want %v", got, idle.BuildReport())
	}

	press := PressKey(KeyA)
	k.UpdateInputState(press)
	got = k.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	if string(got) != string(press.BuildReport()) {
		t.Fatalf("press report = %v, want %v", got, press.BuildReport())
	}

	k.UpdateInputState(Release())
	got = k.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	if string(got) != string(idle.BuildReport()) {
		t.Fatalf("release report = %v, want idle", got)
	}
}

func TestUpdateInputStateKeepsLatest(t *testing.T) {
	k, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	k.UpdateInputState(PressKey(KeyA))
	k.UpdateInputState(PressKey(KeyB))
	got := k.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	want := PressKey(KeyB)
	if string(got) != string(want.BuildReport()) {
		t.Fatalf("current report = %v, want %v", got, want.BuildReport())
	}
}

func TestHandleTransferReturnsCurrentWhenContextCanceled(t *testing.T) {
	k, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	press := PressKey(KeyA)
	k.UpdateInputState(press)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := k.HandleTransfer(ctx, 1, usbip.DirIn, nil)
	if string(got) != string(press.BuildReport()) {
		t.Fatal("canceled USB poll did not return the current key state")
	}
}

func TestHandleTransferWakesOnKeyWithoutKeepAlive(t *testing.T) {
	k, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	prime, cancelPrime := context.WithTimeout(context.Background(), 5*time.Millisecond)
	k.HandleTransfer(prime, 1, usbip.DirIn, nil)
	cancelPrime()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan []byte, 1)
	go func() {
		done <- k.HandleTransfer(ctx, 1, usbip.DirIn, nil)
	}()
	time.Sleep(10 * time.Millisecond)
	want := PressKey(KeyA)
	k.UpdateInputState(want)

	select {
	case got := <-done:
		if string(got) != string(want.BuildReport()) {
			t.Fatalf("report = %v, want %v", got, want.BuildReport())
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("IN did not complete when a key was set")
	}
}

func TestWaitPolledReturnsAfterHostIN(t *testing.T) {
	k, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	g := k.UpdateInputState(PressKey(KeyA))
	k.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)
	if err := k.WaitPolled(g, 50*time.Millisecond); err != nil {
		t.Fatalf("WaitPolled: %v", err)
	}
}

func TestWaitPolledTimesOutWithoutHostIN(t *testing.T) {
	k, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	g := k.UpdateInputState(PressKey(KeyA))
	if err := k.WaitPolled(g, 20*time.Millisecond); err == nil {
		t.Fatal("expected usb poll timeout")
	}
}
