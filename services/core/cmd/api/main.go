package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"
	_ "time/tzdata" // The container has no time zone files.

	"github.com/go-chi/chi/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/clamav"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/email"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/oidc"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/redis"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/storage"
	authdomain "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	authservices "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	eventservices "github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	healthhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/health/handlers"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

const serviceName = "core"

func main() {
	logger := platform.NewLogger(os.Stdout, serviceName)
	settings, err := platform.RequireSettings(append([]string{
		"HTTP_ADDR", "DATABASE_URL", "REDIS_URL", "APP_ENV", "PUBLIC_URL", "DEV_SMTP_ADDR", "TOTP_ENCRYPTION_KEY", "CLAMAV_ADDR",
	}, slices.Concat(platform.NATSSettings, storage.SettingNames)...)...)
	if err != nil {
		logger.Error("read settings", "error", err)
		os.Exit(1)
	}
	addr := settings["HTTP_ADDR"]
	addresses, err := platform.NewAddresses()
	if err != nil {
		logger.Error("read settings", "error", err)
		os.Exit(1)
	}
	secrets, err := authdomain.NewSecretBox(settings["TOTP_ENCRYPTION_KEY"])
	if err != nil {
		logger.Error("read TOTP_ENCRYPTION_KEY", "error", err)
		os.Exit(1)
	}
	mailer, err := email.NewDevelopment(settings["APP_ENV"], settings["DEV_SMTP_ADDR"])
	if err != nil {
		logger.Error("prepare email", "error", err)
		os.Exit(1)
	}
	providers, err := oidc.FromSettings(settings["PUBLIC_URL"])
	if err != nil {
		logger.Error("read the sign-in providers", "error", err)
		os.Exit(1)
	}
	files, err := storage.FromSettings(settings)
	if err != nil {
		logger.Error("prepare file storage", "error", err)
		os.Exit(1)
	}
	scanner, err := clamav.New(settings["CLAMAV_ADDR"])
	if err != nil {
		logger.Error("prepare the virus scanner", "error", err)
		os.Exit(1)
	}
	clock := platform.SystemClock{}
	limiter, err := redis.NewLimiter(settings["REDIS_URL"], clock, logger)
	if err != nil {
		logger.Error("prepare limits", "error", err)
		os.Exit(1)
	}
	defer func() { _ = limiter.Close() }()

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

	events := eventservices.NewRecorder(clock)
	accounts := authservices.NewAccounts(database, clock, events, mailer, secrets, providers, settings["PUBLIC_URL"], logger)
	defer accounts.Close() // Before the database closes.

	documents := newDocuments(database, events, accounts, files, scanner, clock, logger)
	go documents.KeepStorageTidy(stopCtx, database)

	router := chi.NewRouter()
	router.Use(platform.Requests(logger))
	router.Mount("/", healthhttp.NewRouter(database, nc, logger))

	router.Route("/api/v1", publicAPI{
		publicURL: settings["PUBLIC_URL"], database: database, accounts: accounts, events: events,
		limiter: limiter, documents: documents, addresses: addresses, logger: logger,
	}.register)

	server := &http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second}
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
	}
}
