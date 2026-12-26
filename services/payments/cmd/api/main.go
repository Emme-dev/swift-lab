package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/swift-lab/swift-lab/services/payments/internal/platform"
)

const serviceName = "payments"

type messageBus interface {
	IsConnected() bool
}

func main() {
	logger := platform.NewLogger(os.Stdout, serviceName)
	settings, err := platform.RequireSettings(append([]string{"HTTP_ADDR"}, platform.NATSSettings...)...)
	if err != nil {
		logger.Error("read settings", "error", err)
		os.Exit(1)
	}
	addr := settings["HTTP_ADDR"]

	nc, err := platform.ConnectNATS(settings, serviceName, logger)
	if err != nil {
		logger.Error("connect to NATS", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	router := newRouter(nc, logger)
	server := &http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("payments service listening", "address", addr)
		serverErrors <- server.ListenAndServe()
	}()

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped", "error", err)
			os.Exit(1)
		}
	case <-stopCtx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shut down HTTP server", "error", err)
		os.Exit(1)
	}
}

func newRouter(message messageBus, logger *slog.Logger) http.Handler {
	router := chi.NewRouter()
	router.Use(platform.Requests(logger))
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeStatus(w, r, logger, http.StatusOK, "ok")
	})
	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if !message.IsConnected() {
			logger.WarnContext(r.Context(), "service is not ready", "error", "message bus is disconnected")
			writeStatus(w, r, logger, http.StatusServiceUnavailable, "not_ready")
			return
		}
		writeStatus(w, r, logger, http.StatusOK, "ready")
	})
	return router
}

func writeStatus(w http.ResponseWriter, r *http.Request, logger *slog.Logger, code int, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": status}); err != nil {
		logger.ErrorContext(r.Context(), "write health response", "error", err)
	}
}
