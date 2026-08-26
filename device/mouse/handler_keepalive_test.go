package mouse

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/Alia5/VIIPER/usb"
	"github.com/Alia5/VIIPER/usbip"
)

func TestStreamHandlerKeepsConnectionAfterPollTimeout(t *testing.T) {
	m, err := New(nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var dev usb.Device = m
	server, client := net.Pipe()
	t.Cleanup(func() {
		_ = server.Close()
		_ = client.Close()
	})

	errCh := make(chan error, 1)
	go func() {
		errCh <- (&handler{}).StreamHandler()(server, &dev, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()

	state := InputState{Buttons: BtnLeft}
	data, err := state.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary: %v", err)
	}
	if _, err := client.Write(data); err != nil {
		t.Fatalf("write: %v", err)
	}

	_ = client.SetReadDeadline(time.Now().Add(usbPollAckTimeout + 200*time.Millisecond))
	var ack [1]byte
	_, err = io.ReadFull(client, ack[:])
	if err == nil {
		t.Fatal("expected poll-ack timeout, got ACK")
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("read after missed USB poll: %v, want timeout (stream still open)", err)
	}

	_ = client.SetDeadline(time.Now().Add(time.Second))
	if _, err := client.Write(data); err != nil {
		t.Fatalf("write after timeout: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	m.HandleTransfer(context.Background(), 1, usbip.DirIn, nil)

	if _, err := io.ReadFull(client, ack[:]); err != nil {
		t.Fatalf("ACK after USB poll: %v", err)
	}
	if ack[0]&streamPollAck == 0 {
		t.Fatalf("ACK byte = %#x, want poll ack", ack[0])
	}

	select {
	case err := <-errCh:
		t.Fatalf("stream handler exited: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
}
