package handlers

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/go-chi/chi/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

const (
	maxGuardedBody = 64 * 1024
	storeTime      = 5 * time.Second
)

// Access decides whether a signed-in person may use an endpoint (docs/API.md section 3). Rules about
// one item, such as owning it, are checked by the service.
type Access func(services.Principal) error

// AnyAccount allows staff and external people.
func AnyAccount(services.Principal) error { return nil }

// Staff allows any member of staff. External people learn nothing about these endpoints.
func Staff(caller services.Principal) error {
	if caller.Kind != domain.Staff {
		return platform.NotFound()
	}
	return nil
}

// Admin allows a tenant admin with two-factor sign-in.
func Admin(caller services.Principal) error {
	if err := Staff(caller); err != nil {
		return err
	}
	return caller.RequireAdmin()
}

// Owner allows process owners. Whether the person owns the process is checked by the service.
func Owner(caller services.Principal) error {
	if err := Staff(caller); err != nil {
		return err
	}
	if !caller.Has(domain.ProcessOwner) {
		return services.ErrNotAllowed
	}
	return nil
}

// OwnerOrBuilder allows process owners and builders.
func OwnerOrBuilder(caller services.Principal) error {
	if err := Staff(caller); err != nil {
		return err
	}
	if !caller.Has(domain.ProcessOwner) && !caller.Has(domain.Builder) {
		return services.ErrNotAllowed
	}
	return nil
}

// OwnerBuilderOrAdmin allows everyone who may choose the owner of a process.
func OwnerBuilderOrAdmin(caller services.Principal) error {
	if err := OwnerOrBuilder(caller); err == nil || !caller.Has(domain.TenantAdmin) {
		return err
	}
	return Admin(caller)
}

// Handle answers a request of someone who may make it.
type Handle func(w http.ResponseWriter, r *http.Request, caller services.Principal) error

// Guard is the only way to add an endpoint for signed-in people. It checks the session, the role, the
// limits and repeated requests, so that no endpoint can forget one.
type Guard struct {
	handlers *Handlers
	router   chi.Router
}

// Guard adds endpoints to a router below /api/v1.
func (h *Handlers) Guard(router chi.Router) *Guard { return &Guard{h, router} }

// Read adds an endpoint that changes nothing.
func (g *Guard) Read(path string, may Access, handle Handle) {
	g.add(http.MethodGet, path, may, func(w http.ResponseWriter, r *http.Request, caller services.Principal) {
		g.answer(w, r, caller, handle)
	})
}

// Change adds an endpoint that changes something. A repeat with the same Idempotency-Key gets the
// first answer again.
func (g *Guard) Change(method, path string, may Access, handle Handle) {
	g.add(method, path, may, func(w http.ResponseWriter, r *http.Request, caller services.Principal) {
		g.once(w, r, caller, maxGuardedBody, false, handle)
	})
}

// Create is a Change that requires an Idempotency-Key.
func (g *Guard) Create(path string, may Access, handle Handle) {
	g.CreateLarge(path, maxGuardedBody, may, handle)
}

// CreateLarge is Create for a request that may have more bytes than usual.
func (g *Guard) CreateLarge(path string, most int64, may Access, handle Handle) {
	g.add(http.MethodPost, path, may, func(w http.ResponseWriter, r *http.Request, caller services.Principal) {
		g.once(w, r, caller, most, true, handle)
	})
}

// Repeat adds a POST that is safe to repeat by itself and whose answer must not be stored, such as one
// with signed links. It ignores the Idempotency-Key.
func (g *Guard) Repeat(path string, may Access, handle Handle) {
	g.add(http.MethodPost, path, may, func(w http.ResponseWriter, r *http.Request, caller services.Principal) {
		g.answer(w, r, caller, handle)
	})
}

// TakesUpTo gives slow work more time than other requests have. The work goes on when the caller goes
// away, so its result is saved. It must be safe to run twice, because a repeat after a minute starts it
// again.
func TakesUpTo(limit time.Duration, handle Handle) Handle {
	return func(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), limit)
		defer cancel()
		return handle(w, r.WithContext(ctx), caller)
	}
}

func (g *Guard) add(method, path string, may Access, serve func(http.ResponseWriter, *http.Request, services.Principal)) {
	h := g.handlers
	g.router.Method(method, path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		caller, err := h.caller(r, true)
		if err == nil {
			err = h.limitPerson(w, r, caller)
		}
		if err == nil {
			err = may(caller)
		}
		if err != nil {
			platform.Fail(w, r, h.logger, explain(err))
			return
		}
		serve(w, r, caller)
	}))
}

func (h *Handlers) limitPerson(w http.ResponseWriter, r *http.Request, caller services.Principal) error {
	person := platform.Limit{Key: "changes/" + caller.UserID.String(), Uses: 60, Window: time.Minute, OnlyLoad: true}
	if r.Method == http.MethodGet {
		person.Key, person.Uses = "reads/"+caller.UserID.String(), 300
	}
	return h.limit(w, r, person,
		platform.Limit{Key: "tenant/" + caller.TenantID.String(), Uses: 3000, Window: time.Minute, OnlyLoad: true})
}

func (g *Guard) answer(w http.ResponseWriter, r *http.Request, caller services.Principal, handle Handle) {
	if err := handle(w, r, caller); err != nil {
		platform.Fail(w, r, g.handlers.logger, explain(err))
	}
}

// once runs a change at most once for each key.
func (g *Guard) once(w http.ResponseWriter, r *http.Request, caller services.Principal, most int64, needsKey bool, handle Handle) {
	logger, accounts := g.handlers.logger, g.handlers.accounts
	keys := r.Header.Values("Idempotency-Key")
	if len(keys) == 0 && !needsKey {
		g.answer(w, r, caller, handle)
		return
	}
	if len(keys) != 1 || !isID(keys[0]) {
		platform.Fail(w, r, logger, platform.Unreadable("The request needs one Idempotency-Key, which is a UUID."))
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, most))
	if err != nil {
		platform.Fail(w, r, logger, platform.Unreadable("The request cannot be read."))
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	request := bytes.Join([][]byte{[]byte(r.Method), []byte(r.URL.RequestURI()), body}, []byte{0})

	id, earlier, err := accounts.StartRequest(r.Context(), caller, keys[0], request)
	if err != nil {
		platform.Fail(w, r, logger, explain(err))
		return
	}
	if earlier != nil {
		w.Header().Set("Idempotency-Replayed", "true")
		send(w, r, logger, earlier.Status, earlier.Body)
		return
	}

	held := &heldAnswer{ResponseWriter: w, status: http.StatusOK}
	g.answer(held, r, caller, handle)
	// The change is saved by now, so its answer is stored even if the caller has gone.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), storeTime)
	defer cancel()
	keep := held.status < http.StatusInternalServerError && held.status != http.StatusUnauthorized && held.status != http.StatusTooManyRequests
	if err := accounts.FinishRequest(ctx, caller, id, services.StoredAnswer{Status: held.status, Body: held.body.Bytes()}, keep); err != nil {
		logger.ErrorContext(ctx, "store the answer for a repeated request", "error", err)
	}
	send(w, r, logger, held.status, held.body.Bytes())
}

func isID(value string) bool {
	_, err := uuid.Parse(value)
	return err == nil
}

func send(w http.ResponseWriter, r *http.Request, logger *slog.Logger, status int, body []byte) {
	if len(body) > 0 {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil && !errors.Is(err, http.ErrBodyNotAllowed) {
		logger.WarnContext(r.Context(), "write answer", "error", err)
	}
}

// heldAnswer keeps an answer until it is stored.
type heldAnswer struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (h *heldAnswer) WriteHeader(status int)            { h.status = status }
func (h *heldAnswer) Write(content []byte) (int, error) { return h.body.Write(content) }

// PathID reads an ID from the path. A wrong one gets the same answer as an unknown one.
func PathID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		return uuid.Nil(), platform.NotFound()
	}
	return id, nil
}
