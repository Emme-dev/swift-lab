//go:build integration

package contracttest

import (
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
	"github.com/swift-lab/swift-lab/services/core/internal/platform"
)

// These tests need the running system. Start them with "npm run test:stack".

func connect(t *testing.T, user string) *platform.Bus {
	t.Helper()
	bus, err := platform.ConnectNATS(map[string]string{
		"NATS_URL":      os.Getenv("NATS_URL"),
		"NATS_USER":     user,
		"NATS_PASSWORD": os.Getenv("NATS_" + strings.ToUpper(user) + "_PASSWORD"),
	}, "test-"+user, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("connect as %s: %v", user, err)
	}
	t.Cleanup(bus.Close)
	return bus
}

func subscribe(t *testing.T, bus *platform.Bus, subject string) *nats.Subscription {
	t.Helper()
	subscription, err := bus.SubscribeSync(subject)
	if err != nil {
		t.Fatalf("subscribe to %s: %v", subject, err)
	}
	flush(t, bus)
	return subscription
}

func publish(t *testing.T, bus *platform.Bus, subject string, body []byte) {
	t.Helper()
	if err := bus.Publish(subject, body); err != nil {
		t.Fatalf("publish %s: %v", subject, err)
	}
	flush(t, bus)
}

func flush(t *testing.T, bus *platform.Bus) {
	t.Helper()
	if err := bus.FlushTimeout(5 * time.Second); err != nil {
		t.Fatalf("flush: %v", err)
	}
}

func receive(t *testing.T, subscription *nats.Subscription) []byte {
	t.Helper()
	message, err := subscription.NextMsg(30 * time.Second)
	if err != nil {
		t.Fatalf("no message on %s: %v", subscription.Subject, err)
	}
	if err := loadSchema(t, subscription.Subject).Validate(parse(t, message.Data)); err != nil {
		t.Fatalf("the message on %s breaks its contract: %v", subscription.Subject, err)
	}
	return message.Data
}

// The core asks, intelligence (Python) answers, payments (Go) reports, and real-time (TypeScript)
// gets the update. The script checks that real-time accepted it.
func TestMessagesCrossTheQueue(t *testing.T) {
	core := connect(t, "core")
	completed := subscribe(t, core, "agent.task.completed")
	paid := subscribe(t, core, "payment.status.changed")

	body := readFile(t, contracts+"samples/message-agent-task-requested.json")
	request, err := schema.UnmarshalAgentTaskRequested(body)
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}
	publish(t, core, "agent.task.requested", body)

	answer, err := schema.UnmarshalAgentTaskCompleted(receive(t, completed))
	if err != nil {
		t.Fatalf("read answer: %v", err)
	}
	if answer.CorrelationID != request.CorrelationID || answer.TenantID != request.TenantID ||
		answer.Data.ActionID != request.Data.ActionID {
		t.Errorf("the answer belongs to another request: %+v", answer)
	}

	if _, err := schema.UnmarshalPaymentStatusChanged(receive(t, paid)); err != nil {
		t.Errorf("read payment status: %v", err)
	}
	publish(t, core, "notify.user", readFile(t, contracts+"samples/message-notify-user.json"))
}

type rights struct{ publish, subscribe []string }

// The table in docs/API.md section 19.5.
var allowed = map[string]rights{
	"core": {
		publish: []string{
			"intake.job.requested", "intake.job.cancelled", "intake.subjob.requested", "knowledge.article.changed",
			"agent.task.requested", "events.domain.record", "events.domain.payment", "notify.user",
		},
		subscribe: []string{
			"intake.job.progress", "intake.job.completed", "agent.task.completed", "payment.status.changed",
			"events.domain.record", "events.domain.payment", "events.domain.*",
		},
	},
	"intelligence": {
		publish: []string{"intake.job.progress", "intake.job.completed", "agent.task.completed"},
		subscribe: []string{
			"intake.job.requested", "intake.job.cancelled", "intake.subjob.requested", "knowledge.article.changed",
			"agent.task.requested", "events.domain.record", "events.domain.*",
		},
	},
	"payments": {publish: []string{"payment.status.changed"}},
	"realtime": {subscribe: []string{"notify.user"}},
}

func TestEachUserHasOnlyItsSubjects(t *testing.T) {
	subjects := []string{
		"intake.job.requested", "intake.job.cancelled", "intake.subjob.requested", "intake.job.progress",
		"intake.job.completed", "knowledge.article.changed", "agent.task.requested", "agent.task.completed",
		"events.domain.record", "events.domain.payment", "payment.status.changed", "notify.user",
		"$JS.API.INFO", "$JS.API.STREAM.LIST", "$JS.API.CONSUMER.CREATE.EVENTS", "_INBOX.synthetic",
	}
	wildcards := []string{">", "*.*.*", "payment.>", "events.domain.*", "events.*.payment", "_INBOX.>", "$SYS.>"}

	for user, may := range allowed {
		bus := connect(t, user)
		check := func(action, subject string, want bool) {
			flush(t, bus)
			// The server refuses with an error that names the subject, before it answers the flush.
			refusal := strings.ToLower(fmt.Sprintf("%s to %q", action, subject))
			err := bus.LastError()
			got := err == nil || !strings.Contains(strings.ToLower(err.Error()), refusal)
			if got != want {
				t.Errorf("%s, %s %s: allowed = %t, want %t (%v)", user, action, subject, got, want, err)
			}
		}
		for _, subject := range subjects {
			publish(t, bus, subject, []byte("{}"))
			check("publish", subject, slices.Contains(may.publish, subject))
		}
		for _, subject := range slices.Concat(subjects, wildcards) {
			subscription := subscribe(t, bus, subject)
			check("subscription", subject, slices.Contains(may.subscribe, subject))
			_ = subscription.Unsubscribe() // Already gone when it was refused.
		}
	}
}

// NATS accepts these wide subscriptions, but must leave payment events out of them.
func TestPaymentEventsNeverReachIntelligence(t *testing.T) {
	core, intelligence := connect(t, "core"), connect(t, "intelligence")
	for _, subject := range []string{"events.domain.*", "events.domain.>"} {
		events := subscribe(t, intelligence, subject)
		publish(t, core, "events.domain.payment", []byte("{}"))
		publish(t, core, "events.domain.record", []byte("{}"))
		// Messages from one sender keep their order, so the payment event would arrive first.
		message, err := events.NextMsg(5 * time.Second)
		if err != nil {
			t.Fatalf("%s: %v", subject, err)
		}
		if message.Subject != "events.domain.record" {
			t.Errorf("%s delivered %s", subject, message.Subject)
		}
	}
}

func TestSignInNeedsTheRightPassword(t *testing.T) {
	for _, options := range [][]nats.Option{
		nil,
		{nats.UserInfo("payments", "wrong")},
		{nats.UserInfo("payments", os.Getenv("NATS_INTELLIGENCE_PASSWORD"))},
	} {
		if conn, err := nats.Connect(os.Getenv("NATS_URL"), options...); err == nil {
			conn.Close()
			t.Error("a sign-in without the right password was accepted")
		}
	}
}
