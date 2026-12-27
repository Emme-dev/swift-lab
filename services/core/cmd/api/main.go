package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	eventservices "github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	healthhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/health/handlers"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

const serviceName = "core"

func main() {
	logger := platform.NewLogger(os.Stdout, serviceName)
	settings, err := platform.RequireSettings(append([]string{"HTTP_ADDR", "DATABASE_URL"}, platform.NATSSettings...)...)
	if err != nil {
		logger.Error("read settings", "error", err)
		os.Exit(1)
	}
	addr := settings["HTTP_ADDR"]

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelStartup()

	database, err := postgres.Open(startupCtx, settings["DATABASE_URL"])
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	nc, err := platform.ConnectNATS(settings, serviceName, logger)
	if err != nil {
		logger.Error("connect to NATS", "error", err)
		os.Exit(1)
	}
	defer nc.Close()

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go eventservices.KeepPartitionsReady(stopCtx, database.PrepareEventPartitions, logger)

	router := chi.NewRouter()
	router.Use(platform.Requests(logger))
	router.Mount("/", healthhttp.NewRouter(database, nc, logger))

	server := &http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("core service listening", "address", addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped", "error", err)
			os.Exit(1)
		}
	case <-stopCtx.Done():
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shut down HTTP server", "error", err)
		os.Exit(1)
	}
}
