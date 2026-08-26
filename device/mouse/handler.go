package mouse

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"time"

	"github.com/Alia5/VIIPER/device"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/usb"
)

const (
	streamPollAck     byte = 0x80
	usbPollAckTimeout      = 500 * time.Millisecond
)

func init() {
	api.RegisterDevice("mouse", &handler{})
}

type handler struct{}

func (h *handler) CreateDevice(o *device.CreateOptions) (usb.Device, error) { return New(o) }

func (h *handler) StreamHandler() api.StreamHandlerFunc {
	return func(conn net.Conn, devPtr *usb.Device, logger *slog.Logger) error {
		if devPtr == nil || *devPtr == nil {
			return fmt.Errorf("nil device")
		}
		mdev, ok := (*devPtr).(*Mouse)
		if !ok {
			return fmt.Errorf("device is not mouse")
		}

		buf := make([]byte, 9)
		for {
			if _, err := io.ReadFull(conn, buf); err != nil {
				if err == io.EOF {
					logger.Info("client disconnected")
					return nil
				}
				return fmt.Errorf("read input state: %w", err)
			}

			var state InputState
			if err := state.UnmarshalBinary(buf); err != nil {
				return fmt.Errorf("unmarshal input state: %w", err)
			}
			gen := mdev.UpdateInputState(state)
			if err := mdev.WaitPolled(gen, usbPollAckTimeout); err != nil {
				// The host stopped IN-polling (USB suspend, unlink stall).
				// Keep the stream: closing it leaves tools "on" with a dead
				// HID path until the user restarts VIIPER.
				logger.Warn("mouse usb poll timeout, keeping stream", "error", err)
				continue
			}
			if _, err := conn.Write([]byte{streamPollAck}); err != nil {
				return fmt.Errorf("write poll ack: %w", err)
			}
		}
	}
}

func (h *handler) UpdateMetaState(meta string, dev *usb.Device) error {
	return nil
}
