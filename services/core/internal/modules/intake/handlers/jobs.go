package handlers

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	auth "github.com/swift-lab/swift-lab/services/core/internal/modules/auth/services"
	processes "github.com/swift-lab/swift-lab/services/core/internal/modules/blueprints/services"
	"github.com/swift-lab/swift-lab/services/core/internal/modules/intake/services"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

func (h handlers) startJob(w http.ResponseWriter, r *http.Request, caller auth.Principal) error {
	var body api.CreateIntakeJobJSONBody
	if err := platform.ReadJSON(w, r, &body); err != nil {
		return err
	}
	if err := platform.CheckID("sopDocumentId", body.SopDocumentId); err != nil {
		return err
	}
	id, err := uuid.Parse(body.SopDocumentId)
	if err != nil {
		return err
	}
	job, err := h.documents.StartJob(r.Context(), caller, id)
	if errors.Is(err, services.ErrNoDocument) || errors.Is(err, processes.ErrNoProcess) {
		return platform.Invalid("sopDocumentId", "not_found", "This document does not exist, or you cannot see it.")
	}
	if limit, ok := errors.AsType[*services.JobLimitError](err); ok {
		return &platform.Problem{
			Status: http.StatusTooManyRequests, Code: "rate_limited", RetryAfter: limit.Wait,
			Message: "Your workspace has started 20 jobs in the last 24 hours. Try again later.",
		}
	}
	if err != nil {
		return h.explain(r, err)
	}
	// Intelligence reports progress, questions and cost from phase 5 on.
	platform.Answer(w, r, h.logger, http.StatusAccepted, api.IntakeJob{
		Id: job.ID, ProcessId: job.ProcessID, SopDocumentId: job.SopDocumentID, State: api.IntakeJobState(job.State),
		RequestedBy: api.Ref{Id: job.RequestedBy, Name: job.RequesterName}, CreatedAt: job.CreatedAt, AllowedActions: []string{},
	})
	return nil
}
