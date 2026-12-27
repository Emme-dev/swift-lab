package main

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/adapters/postgres"
	authhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/handlers"
	authservices "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	processhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/blueprints/handlers"
	processservices "github.com/swift-lab/swift-lab/services/core/internal/modules/blueprints/services"
	eventservices "github.com/swift-lab/swift-lab/services/core/internal/modules/events/services"
	reporthttp "github.com/swift-lab/swift-lab/services/core/internal/modules/notifications/handlers"
	tenanthttp "github.com/swift-lab/swift-lab/services/core/internal/modules/tenants/handlers"
	tenantservices "github.com/swift-lab/swift-lab/services/core/internal/modules/tenants/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// publicAPI is everything below /api/v1.
type publicAPI struct {
	publicURL string
	database  *postgres.Database
	accounts  *authservices.Accounts
	events    *eventservices.Recorder
	limiter   ports.Limiter
	addresses platform.Addresses
	logger    *slog.Logger
}

func (p publicAPI) register(router chi.Router) {
	router.Use(platform.PublicAPI(p.publicURL, p.logger))
	router.NotFound(func(w http.ResponseWriter, r *http.Request) { platform.Fail(w, r, p.logger, platform.NotFound()) })
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) { platform.Fail(w, r, p.logger, platform.NotFound()) })

	signIn := authhttp.New(p.accounts, p.limiter, p.addresses, p.logger)
	signIn.Register(router)
	guard := signIn.Guard(router)
	signIn.RegisterPeople(guard)
	departments := tenantservices.NewDepartments(p.database, p.events, p.accounts)
	tenanthttp.Register(guard, departments, p.logger)
	processhttp.Register(guard, processservices.NewProcesses(p.database, p.events, p.accounts, departments), p.logger)
	reporthttp.Register(guard, p.logger)
}
