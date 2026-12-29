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
	intakehttp "github.com/swift-lab/swift-lab/services/core/internal/modules/intake/handlers"
	intakeservices "github.com/swift-lab/swift-lab/services/core/internal/modules/intake/services"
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
	documents *intakeservices.Documents
	addresses platform.Addresses
	logger    *slog.Logger
}

// newDocuments connects the intake module, which also works outside requests.
func newDocuments(database *postgres.Database, events *eventservices.Recorder, accounts *authservices.Accounts, files ports.FileStore, scanner ports.FileScanner, clock ports.Clock, logger *slog.Logger) *intakeservices.Documents {
	processes := processservices.NewProcesses(database, events, accounts, tenantservices.NewDepartments(database, events, accounts))
	return intakeservices.NewDocuments(database, events, processes, accounts, files, scanner, clock, logger)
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
	processes := processservices.NewProcesses(p.database, p.events, p.accounts, departments)
	processhttp.Register(guard, processes, p.logger)
	intakehttp.Register(guard, p.documents, p.limiter, p.logger)
	reporthttp.Register(guard, p.logger)
}
