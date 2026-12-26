package platform

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/nats-io/nats.go"
)

// NATSSettings are the settings that ConnectNATS needs.
var NATSSettings = []string{"NATS_URL", "NATS_USER", "NATS_PASSWORD"}

// Bus is a NATS connection that knows at once whether it is connected.
type Bus struct {
	*nats.Conn
	connected atomic.Bool
}

// IsConnected replaces the client's own method, which waits for each reconnection attempt and so
// could hold up a readiness check for many seconds.
func (b *Bus) IsConnected() bool { return b.connected.Load() }

// ConnectNATS signs in as the service's own NATS user. Later connection losses are retried without
// end, and logged.
func ConnectNATS(settings map[string]string, service string, logger *slog.Logger) (*Bus, error) {
	bus := &Bus{}
	bus.connected.Store(true)
	conn, err := nats.Connect(settings["NATS_URL"],
		nats.Name(service),
		nats.UserInfo(settings["NATS_USER"], settings["NATS_PASSWORD"]),
		nats.Timeout(5*time.Second),
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			bus.connected.Store(false)
			logger.Warn("NATS disconnected", "error", err)
		}),
		nats.ReconnectHandler(func(*nats.Conn) {
			bus.connected.Store(true)
			logger.Info("NATS reconnected")
		}),
		nats.ClosedHandler(func(*nats.Conn) {
			bus.connected.Store(false)
			logger.Info("NATS connection closed")
		}),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			logger.Error("NATS error", "error", err)
		}),
	)
	if err != nil {
		return nil, err
	}
	bus.Conn = conn
	return bus, nil
}
