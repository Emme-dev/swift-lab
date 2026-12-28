// Package handlers serves the sign-in endpoints. docs/API.md section 4 explains them.
package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/domain"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	accessCookie    = "__Host-sl_access"
	refreshCookie   = "__Secure-sl_refresh"
	challengeCookie = "__Secure-sl_challenge"
	authPath        = "/api/v1/auth"

	quarter      = 15 * time.Minute
	maxUserAgent = 400
)

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// Handlers turns requests into calls of the auth module.
type Handlers struct {
	accounts  *services.Accounts
	limiter   ports.Limiter
	addresses platform.Addresses
	logger    *slog.Logger
}

// New connects the parts.
func New(accounts *services.Accounts, limiter ports.Limiter, addresses platform.Addresses, logger *slog.Logger) *Handlers {
	return &Handlers{accounts, limiter, addresses, logger}
}

// Register adds the endpoints below /api/v1.
func (h *Handlers) Register(router chi.Router) {
	for address, handle := range map[string]func(http.ResponseWriter, *http.Request) error{
		"POST /auth/sign-in":                    h.signIn,
		"GET /auth/workspaces/{address}":        h.workspace,
		"GET /auth/providers":                   h.providers,
		"POST /auth/{provider}/start":           h.startAtProvider,
		"GET /auth/{provider}/callback":         h.finishAtProvider,
		"POST /auth/two-factor":                 h.enterCode,
		"POST /auth/two-factor/recovery":        h.enterRecoveryCode,
		"POST /auth/two-factor/setup":           h.startSetup,
		"POST /auth/two-factor/confirm":         h.confirmSetup,
		"POST /auth/refresh":                    h.refresh,
		"GET /auth/session":                     h.session,
		"POST /auth/sign-out":                   h.signOut,
		"POST /auth/password-reset":             h.requestReset,
		"POST /auth/password-reset/confirm":     h.confirmReset,
		"GET /auth/invitations/{token}":         h.invitation,
		"POST /auth/invitations/{token}/accept": h.acceptInvitation,
	} {
		method, path, _ := strings.Cut(address, " ")
		router.Method(method, path, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := handle(w, r); err != nil {
				platform.Fail(w, r, h.logger, explain(err))
			}
		}))
	}
}

// explain gives known errors their answer. Others stay as they are and become a 500.
func explain(err error) error {
	var locked *services.LockedError
	if errors.As(err, &locked) {
		return lockedProblem(locked.Remaining)
	}
	for known, problem := range map[error]*platform.Problem{
		services.ErrSignInFailed: {Status: http.StatusUnauthorized, Code: "sign_in_failed",
			Message: "Sign-in failed. Check what you entered and try again. After ten failed attempts an account is locked for 15 minutes."},
		services.ErrLinkNotValid: {Status: http.StatusUnprocessableEntity, Code: "link_not_valid",
			Message: "This link has expired or was already used. Ask for a new one."},
		services.ErrTwoFactorIsOn: {Status: http.StatusConflict, Code: "invalid_state",
			Message: "Two-factor sign-in is already on. To change your device, ask an admin to reset it."},
		services.ErrTwoFactorIsOff: {Status: http.StatusConflict, Code: "invalid_state",
			Message: "This person has not set up two-factor sign-in."},
		services.ErrOwnTwoFactor: {Status: http.StatusConflict, Code: "invalid_state",
			Message: "You cannot reset your own two-factor sign-in. Ask another admin, or Swift Lab support if you are the only one."},
		services.ErrNotAllowed: {Status: http.StatusForbidden, Code: "not_allowed", Message: "Your role does not allow this."},
		services.ErrTwoFactorNeeded: {Status: http.StatusForbidden, Code: "two_factor_required",
			Message: "Set up two-factor sign-in first."},
		services.ErrNoSuchUser: platform.NotFound(),
		services.ErrNoProvider: platform.NotFound(),
		services.ErrNoWorkspace: {Status: http.StatusNotFound, Code: "not_found",
			Message: "Check the workspace address and try again. Your admin can tell you the right one."},
		services.ErrCancelled: {Status: http.StatusUnauthorized, Code: "sign_in_cancelled", Message: "Sign-in was cancelled."},
		services.ErrIdentityTaken: platform.Conflict("already_exists",
			"Someone in this workspace already uses this account."),
		services.ErrProviderDown: {Status: http.StatusServiceUnavailable, Code: "dependency_unavailable", RetryAfter: time.Minute,
			Message: "This way to sign in is not available now. Use another one, or try again soon."},
		services.ErrWrongState: platform.Conflict("invalid_state", "This is not possible in the person's current state."),
		services.ErrLastAdmin: platform.Conflict("invalid_state",
			"This is the last active tenant admin. Make someone else an admin first."),
		services.ErrEmailTaken:     platform.Conflict("already_exists", "Someone in this workspace already has this email address."),
		services.ErrNoDepartment:   platform.Invalid("departmentId", "not_found", "This department does not exist."),
		services.ErrWrongPassword:  platform.Invalid("currentPassword", "wrong", "This is not your current password."),
		services.ErrTimeZone:       platform.Invalid("timeZone", "invalid", "Choose a time zone, such as Africa/Lagos."),
		services.ErrRequestRunning: platform.Conflict("request_in_progress", "The first request is still running. Try again in a moment."),
		services.ErrKeyReused: {Status: http.StatusUnprocessableEntity, Code: "idempotency_key_reused",
			Message: "This key was already used for another request."},
		domain.ErrInvalidEmail:    platform.Invalid("email", "invalid", "Enter a valid email address."),
		domain.ErrInvalidRoles:    platform.Invalid("roles", "invalid", "Choose each role once. Only a manager can be limited to a department."),
		services.ErrWrongCode:     platform.Invalid("code", "wrong", "This code is not right. Enter the newest code from your app."),
		domain.ErrInvalidPassword: platform.Invalid("password", "length", "Use 12 to 200 characters."),
		domain.ErrInvalidName:     platform.Invalid("name", "invalid", "Enter a name of 1 to 200 characters."),
	} {
		if errors.Is(err, known) {
			return problem
		}
	}
	return err
}

func lockedProblem(remaining time.Duration) *platform.Problem {
	minutes := int(math.Ceil(remaining.Minutes()))
	unit := "minutes"
	if minutes == 1 {
		unit = "minute"
	}
	return &platform.Problem{
		Status: http.StatusTooManyRequests, Code: "account_locked", RetryAfter: remaining,
		Message: fmt.Sprintf("Too many attempts. Try again in %d %s.", minutes, unit),
	}
}

// Limits (docs/API.md section 20).
func (h *Handlers) byAddress(r *http.Request) platform.Limit {
	return platform.Limit{Key: "sign-in/address/" + h.addresses.Of(r), Uses: 60, Window: quarter}
}

func (h *Handlers) limit(w http.ResponseWriter, r *http.Request, limits ...platform.Limit) error {
	return platform.UseLimits(w, r, h.limiter, limits...)
}

// An email address counts inside its workspace, written the same way however it was typed.
func accountKey(workspace, email string) string {
	return strings.ToLower(strings.TrimSpace(workspace) + "/" + strings.TrimSpace(email))
}

func checkAccount(workspace, email string) error {
	if length := utf8.RuneCountInString(workspace); length < 1 || length > 100 {
		return platform.Invalid("workspace", "length", "Enter the address of your workspace.")
	}
	if _, err := domain.NormalizeEmail(email); err != nil {
		return platform.Invalid("email", "invalid", "Enter a valid email address.")
	}
	return nil
}

func (h *Handlers) workspace(w http.ResponseWriter, r *http.Request) error {
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return err
	}
	name, err := h.accounts.CompanyName(r.Context(), chi.URLParam(r, "address"))
	if err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, http.StatusOK, map[string]string{"companyName": name})
	return nil
}

func (h *Handlers) signIn(w http.ResponseWriter, r *http.Request) error {
	var body api.SignInJSONBody
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return err
	}
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if err := checkAccount(body.Workspace, body.Email); err != nil {
		return err
	}
	if length := utf8.RuneCountInString(body.Password); length < 1 || length > 200 {
		return platform.Invalid("password", "length", "Enter your password.")
	}
	account := platform.Limit{Key: "sign-in/account/" + accountKey(body.Workspace, body.Email), Uses: 10, Window: quarter}
	if err := h.limit(w, r, account); err != nil {
		return err
	}
	outcome, err := h.accounts.SignIn(r.Context(), body.Workspace, body.Email, body.Password, userAgent(r))
	return h.next(w, r, outcome, err)
}

// next sets the cookies of an outcome and says which step follows.
func (h *Handlers) next(w http.ResponseWriter, r *http.Request, outcome services.Outcome, err error) error {
	if err != nil {
		return err
	}
	h.setCookies(w, outcome)
	platform.Answer(w, r, h.logger, http.StatusOK, api.SignInResult{Status: api.SignInResultStatus(outcome.Status)})
	return nil
}

func (h *Handlers) setCookies(w http.ResponseWriter, outcome services.Outcome) {
	if outcome.Session == nil {
		setCookie(w, challengeCookie, outcome.Challenge, domain.ChallengeLifetime)
		return
	}
	setSession(w, *outcome.Session)
	setCookie(w, challengeCookie, "", 0)
}

func setSession(w http.ResponseWriter, tokens services.Tokens) {
	setCookie(w, accessCookie, tokens.Access, domain.AccessLifetime)
	setCookie(w, refreshCookie, tokens.Refresh, domain.SessionLifetime)
}

func clearSession(w http.ResponseWriter) {
	setCookie(w, accessCookie, "", 0)
	setCookie(w, refreshCookie, "", 0)
}

// setCookie removes the cookie when it has no lifetime. The access cookie must also arrive with a
// click on a link in an email, and the provider cookie when the provider sends the browser back. The
// others are sent only by our own pages.
func setCookie(w http.ResponseWriter, name, value string, lifetime time.Duration) {
	cookie := http.Cookie{
		Name: name, Value: value, Path: authPath, MaxAge: int(lifetime.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	}
	if name == accessCookie {
		cookie.Path, cookie.SameSite = "/", http.SameSiteLaxMode
	}
	if name == providerCookie {
		cookie.SameSite = http.SameSiteLaxMode
	}
	if lifetime <= 0 {
		cookie.MaxAge = -1
	}
	http.SetCookie(w, &cookie)
}

func cookie(r *http.Request, name string) string {
	found, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return found.Value
}

func userAgent(r *http.Request) string {
	agent := r.UserAgent()
	return agent[:min(len(agent), maxUserAgent)]
}

// limitCodes counts attempts in one sign-in. Every wrong code also counts towards the account's lock.
func (h *Handlers) limitCodes(w http.ResponseWriter, r *http.Request) error {
	return h.limit(w, r, h.byAddress(r),
		platform.Limit{Key: "sign-in/challenge/" + cookie(r, challengeCookie), Uses: 10, Window: quarter})
}

func (h *Handlers) enterCode(w http.ResponseWriter, r *http.Request) error {
	if err := h.limitCodes(w, r); err != nil {
		return err
	}
	var body api.VerifyTwoFactorJSONBody
	if err := readCode(w, r, &body, &body.Code); err != nil {
		return err
	}
	outcome, err := h.accounts.EnterCode(r.Context(), cookie(r, challengeCookie), body.Code, userAgent(r))
	return h.next(w, r, outcome, err)
}

func readCode(w http.ResponseWriter, r *http.Request, body any, code *string) error {
	if err := platform.ReadJSON(w, r, body); err != nil {
		return err
	}
	if !sixDigits.MatchString(*code) {
		return platform.Invalid("code", "invalid", "Enter the 6 digits from your app.")
	}
	return nil
}

func (h *Handlers) enterRecoveryCode(w http.ResponseWriter, r *http.Request) error {
	if err := h.limitCodes(w, r); err != nil {
		return err
	}
	var body api.UseRecoveryCodeJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if length := utf8.RuneCountInString(body.RecoveryCode); length < 16 || length > 40 {
		return platform.Invalid("recoveryCode", "length", "Enter one of your recovery codes.")
	}
	outcome, err := h.accounts.EnterRecoveryCode(r.Context(), cookie(r, challengeCookie), body.RecoveryCode, userAgent(r))
	return h.next(w, r, outcome, err)
}

// Someone who is signing in has a challenge. Someone who is signed in sets it up from their profile.
func (h *Handlers) startSetup(w http.ResponseWriter, r *http.Request) error {
	if err := h.limitCodes(w, r); err != nil {
		return err
	}
	var setup services.Setup
	var err error
	if token := cookie(r, challengeCookie); token != "" {
		setup, err = h.accounts.StartSetup(r.Context(), token)
	} else {
		var caller services.Principal
		if caller, err = h.caller(r, true); err == nil {
			setup, err = h.accounts.StartOwnSetup(r.Context(), caller)
		}
	}
	if err != nil {
		return err
	}
	platform.Answer(w, r, h.logger, http.StatusOK, api.TwoFactorSetup{Secret: setup.Secret, OtpauthUri: setup.URI})
	return nil
}

func (h *Handlers) confirmSetup(w http.ResponseWriter, r *http.Request) error {
	if err := h.limitCodes(w, r); err != nil {
		return err
	}
	var body api.ConfirmTwoFactorSetupJSONBody
	if err := readCode(w, r, &body, &body.Code); err != nil {
		return err
	}
	var codes []string
	if token := cookie(r, challengeCookie); token != "" {
		outcome, shown, err := h.accounts.ConfirmSetup(r.Context(), token, body.Code, userAgent(r))
		if err != nil {
			return err
		}
		h.setCookies(w, outcome)
		codes = shown
	} else {
		caller, err := h.caller(r, true)
		if err != nil {
			return err
		}
		if codes, err = h.accounts.ConfirmOwnSetup(r.Context(), caller, body.Code); err != nil {
			return err
		}
	}
	platform.Answer(w, r, h.logger, http.StatusOK, api.TwoFactorConfirmed{Status: services.SignedIn, RecoveryCodes: codes})
	return nil
}

// caller finds the signed-in person.
func (h *Handlers) caller(r *http.Request, isActivity bool) (services.Principal, error) {
	return signedIn(cookie(r, accessCookie), func(token string) (services.Principal, error) {
		return h.accounts.Authenticate(r.Context(), token, isActivity)
	})
}

func signedIn(token string, find func(string) (services.Principal, error)) (services.Principal, error) {
	if token == "" {
		return services.Principal{}, &platform.Problem{Status: http.StatusUnauthorized, Code: "not_signed_in", Message: "Sign in to continue."}
	}
	caller, err := find(token)
	if errors.Is(err, services.ErrNotSignedIn) {
		return services.Principal{}, &platform.Problem{Status: http.StatusUnauthorized, Code: "session_expired", Message: "Your session has ended. Sign in again."}
	}
	return caller, err
}

func (h *Handlers) refresh(w http.ResponseWriter, r *http.Request) error {
	var tokens services.Tokens
	caller, err := signedIn(cookie(r, refreshCookie), func(token string) (caller services.Principal, err error) {
		tokens, caller, err = h.accounts.Refresh(r.Context(), token)
		return caller, err
	})
	if err != nil {
		if errors.As(err, new(*platform.Problem)) {
			clearSession(w)
		}
		return err
	}
	setSession(w, tokens)
	h.answerSession(w, r, caller)
	return nil
}

func (h *Handlers) session(w http.ResponseWriter, r *http.Request) error {
	caller, err := h.caller(r, false)
	if err != nil {
		return err
	}
	h.answerSession(w, r, caller)
	return nil
}

func (h *Handlers) answerSession(w http.ResponseWriter, r *http.Request, caller services.Principal) {
	session := api.Session{
		Roles: showRoles(caller.Roles), IdleExpiresAt: caller.IdleExpiresAt.UTC(), ExpiresAt: caller.ExpiresAt.UTC(),
	}
	if session.IdleExpiresAt.After(session.ExpiresAt) {
		session.IdleExpiresAt = session.ExpiresAt
	}
	session.Tenant.Id, session.Tenant.Name = caller.TenantID.String(), caller.TenantName
	session.User.Id, session.User.Name, session.User.Email = caller.UserID.String(), caller.UserName, caller.Email
	session.User.Kind, session.User.TimeZone = api.SessionUserKind(caller.Kind), caller.TimeZone
	for _, area := range domain.Areas(caller.Kind, caller.RoleNames(), caller.HasTwoFactor) {
		session.Areas = append(session.Areas, api.SessionAreas(area))
	}
	platform.Answer(w, r, h.logger, http.StatusOK, session)
}

func (h *Handlers) signOut(w http.ResponseWriter, r *http.Request) error {
	// The generated type cannot tell a missing value from false.
	var body struct {
		Everywhere *bool `json:"everywhere"`
	}
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if body.Everywhere == nil {
		return platform.Invalid("everywhere", "required", "Say whether to sign out everywhere.")
	}
	caller, err := h.caller(r, false)
	if err != nil {
		return err
	}
	if err := h.accounts.SignOut(r.Context(), caller, *body.Everywhere); err != nil {
		return err
	}
	clearSession(w)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) requestReset(w http.ResponseWriter, r *http.Request) error {
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return err
	}
	var body api.RequestPasswordResetJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if err := checkAccount(body.Workspace, body.Email); err != nil {
		return err
	}
	account := platform.Limit{Key: "password-reset/" + accountKey(body.Workspace, body.Email), Uses: 3, Window: time.Hour}
	if err := h.limit(w, r, account); err != nil {
		return err
	}
	h.accounts.RequestPasswordReset(r.Context(), body.Workspace, body.Email)
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (h *Handlers) confirmReset(w http.ResponseWriter, r *http.Request) error {
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return err
	}
	var body api.ConfirmPasswordResetJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	err := h.accounts.ResetPassword(r.Context(), body.Token, body.NewPassword)
	if errors.Is(err, domain.ErrInvalidPassword) {
		return platform.Invalid("newPassword", "length", "Use 12 to 200 characters.")
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) invitation(w http.ResponseWriter, r *http.Request) error {
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return err
	}
	company, email, err := h.accounts.Invitation(r.Context(), chi.URLParam(r, "token"))
	if err != nil {
		return invitationProblem(err)
	}
	platform.Answer(w, r, h.logger, http.StatusOK, map[string]string{"companyName": company, "email": email})
	return nil
}

func (h *Handlers) acceptInvitation(w http.ResponseWriter, r *http.Request) error {
	if err := h.limit(w, r, h.byAddress(r)); err != nil {
		return err
	}
	var body api.AcceptInvitationJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	outcome, err := h.accounts.AcceptInvitation(r.Context(), chi.URLParam(r, "token"), body.Name, body.Password, userAgent(r))
	return h.next(w, r, outcome, invitationProblem(err))
}

func invitationProblem(err error) error {
	if errors.Is(err, services.ErrLinkNotValid) {
		return platform.NotFound()
	}
	return err
}
