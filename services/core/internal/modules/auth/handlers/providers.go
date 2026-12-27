package handlers

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

const (
	providerCookie   = "__Secure-sl_provider"
	providerLifetime = 10 * time.Minute
	signInPage       = "/sign-in"
	invitationPage   = "/invitation"
)

// A path on our own site, in printable ASCII. "//" and "/\" would lead to another site.
var ownPath = regexp.MustCompile(`^/([!-.0-\[\]-~][!-\[\]-~]{0,298})?$`)

// startedSignIn is what the browser keeps while it is at the provider.
type startedSignIn struct {
	services.ProviderSignIn
	ReturnPath string
}

func (h *Handlers) providers(w http.ResponseWriter, r *http.Request) error {
	limit := platform.Limit{Key: "providers/" + h.addresses.Of(r), Uses: 300, Window: time.Minute, OnlyLoad: true}
	if err := h.limit(w, r, limit); err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, http.StatusOK, map[string][]string{"providers": append([]string{}, h.accounts.Providers()...)})
	return nil
}

func (h *Handlers) startAtProvider(w http.ResponseWriter, r *http.Request) error {
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return err
	}
	var body api.StartProviderSignInJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	read := func(field string, value *string) (string, error) {
		if value == nil {
			return "", nil
		}
		if length := utf8.RuneCountInString(*value); length < 1 || length > 100 {
			return "", platform.Invalid(field, "length", "This has the wrong length.")
		}
		return *value, nil
	}
	workspace, err := read("workspace", body.Workspace)
	if err != nil {
		return err
	}
	invitation, err := read("invitation", body.Invitation)
	if err != nil {
		return err
	}
	if (workspace == "") == (invitation == "") {
		return platform.Invalid("workspace", "required", "Enter the address of your workspace.")
	}
	address, sent, err := h.accounts.StartAtProvider(r.Context(), chi.URLParam(r, "provider"), workspace, invitation)
	if err != nil {
		return invitationProblem(err)
	}
	started := startedSignIn{ProviderSignIn: sent, ReturnPath: "/"}
	if body.ReturnPath != nil && ownPath.MatchString(*body.ReturnPath) {
		started.ReturnPath = *body.ReturnPath
	}
	text, err := json.Marshal(started)
	if err != nil {
		return err
	}
	setCookie(w, providerCookie, base64.RawURLEncoding.EncodeToString(text), providerLifetime)
	platform.Answer(w, r, h.logger, http.StatusOK, map[string]string{"location": address})
	return nil
}

// finishAtProvider answers a browser and not our own code, so every result is one of our pages.
func (h *Handlers) finishAtProvider(w http.ResponseWriter, r *http.Request) error {
	name := chi.URLParam(r, "provider")
	if !h.accounts.HasProvider(name) {
		return platform.NotFound()
	}
	started := readStarted(cookie(r, providerCookie))
	setCookie(w, providerCookie, "", 0) // Works once.
	outcome, err := h.finish(w, r, name, started)
	if err != nil {
		page := signInPage
		if started.Invitation != "" {
			page = invitationPage
		}
		h.goTo(w, page, url.Values{"problem": {h.problemCode(r, err)}, "reference": {platform.RequestID(r.Context())}})
		return nil
	}
	h.setCookies(w, outcome)
	if outcome.Session == nil {
		h.goTo(w, signInPage, url.Values{"next": {outcome.Status}, "returnPath": {started.ReturnPath}})
		return nil
	}
	h.goTo(w, started.ReturnPath, nil)
	return nil
}

func (h *Handlers) finish(w http.ResponseWriter, r *http.Request, name string, started startedSignIn) (services.Outcome, error) {
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return services.Outcome{}, err
	}
	query := r.URL.Query()
	if started.Provider != name || !services.IsSameSignIn(started.ProviderSignIn, query.Get("state")) {
		return services.Outcome{}, services.ErrSignInFailed
	}
	if query.Get("error") == "access_denied" {
		return services.Outcome{}, services.ErrCancelled
	}
	return h.accounts.FinishAtProvider(r.Context(), started.ProviderSignIn, query.Get("state"), query.Get("code"), userAgent(r))
}

// readStarted returns nothing for a missing or damaged cookie. Its content needs no signature: the
// provider and the database check every part of it.
func readStarted(value string) (started startedSignIn) {
	text, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || json.Unmarshal(text, &started) != nil || !ownPath.MatchString(started.ReturnPath) {
		return startedSignIn{}
	}
	return started
}

func (h *Handlers) problemCode(r *http.Request, err error) string {
	if errors.Is(err, services.ErrProviderDown) {
		h.logger.ErrorContext(r.Context(), "sign-in at a provider failed", "error", err)
	}
	var problem *platform.Problem
	if errors.As(explain(err), &problem) {
		return problem.Code
	}
	h.logger.ErrorContext(r.Context(), "request failed", "error", err)
	return "internal_error"
}

// goTo sends the browser to our own site, whatever the path is.
func (h *Handlers) goTo(w http.ResponseWriter, path string, query url.Values) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	w.Header().Set("Location", h.accounts.PublicURL()+path)
	w.WriteHeader(http.StatusFound)
}
