// Package handlers receives reports from the web app.
package handlers

import (
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	authhttp "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/handlers"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

// Register adds the endpoint.
func Register(guard *authhttp.Guard, logger *slog.Logger) {
	guard.Change(http.MethodPost, "/client-errors", authhttp.AnyAccount, func(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
		return report(w, r, caller, logger)
	})
}

func report(w http.ResponseWriter, r *http.Request, caller auth.Principal, logger *slog.Logger) error {
	var body api.ReportClientErrorJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	for _, field := range []struct {
		name, value string
		most        int
	}{{"message", body.Message, 2000}, {"path", body.Path, 500}, {"release", body.Release, 100}} {
		if length := utf8.RuneCountInString(field.value); length < 1 || length > field.most {
			return platform.Invalid(field.name, "length", "This has the wrong length.")
		}
	}
	failed := ""
	if body.RequestId != nil {
		if err := platform.CheckID("requestId", *body.RequestId); err != nil {
			return err
		}
		failed = *body.RequestId
	}
	logger.WarnContext(r.Context(), "browser error",
		"tenant_id", caller.TenantID.String(), "message", clean(body.Message), "path", clean(body.Path),
		"release", clean(body.Release), "failed_request_id", failed)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var (
	afterPath = regexp.MustCompile(`[?#]\S*`)
	email     = regexp.MustCompile(`\S+@\S+`)
	secret    = regexp.MustCompile(`[\w-]{40,}`)
)

// clean removes query strings, email addresses and anything long enough to be a token. The web app
// should not send them, but a browser puts whole addresses in some messages.
func clean(text string) string {
	text = strings.ToValidUTF8(text, "")
	text = afterPath.ReplaceAllString(text, "")
	text = email.ReplaceAllString(text, "[removed]")
	return secret.ReplaceAllString(text, "[removed]")
}
