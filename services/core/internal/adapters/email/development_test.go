package email

import (
	"errors"
	"io"
	"net/mail"
	"strings"
	"testing"
	"time"

	"mime/quotedprintable"

	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

func TestTheTestInboxIsRefusedOutsideDevelopment(t *testing.T) {
	for _, environment := range []string{"", "production", "staging", "Development"} {
		if _, err := NewDevelopment(environment, "mailpit:1025"); !errors.Is(err, ErrOnlyForDevelopment) {
			t.Errorf("%q: error = %v", environment, err)
		}
	}
	if _, err := NewDevelopment("development", "mailpit:1025"); err != nil {
		t.Error(err)
	}
}

func TestAMessageKeepsItsTextAndHeaders(t *testing.T) {
	text := "Dear Adé,\n\n" + strings.Repeat("long ", 40) + "\nhttps://example.test/#a=b\n"
	raw, err := compose(ports.Email{To: "ade@example.test", Subject: "Ẹ káàbọ̀\r\nBcc: other@example.test", Text: text}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	message, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if message.Header.Get("Bcc") != "" {
		t.Error("the subject added a header")
	}
	body, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.ReplaceAll(string(body), "\r\n", "\n"); got != text {
		t.Errorf("text = %q", got)
	}
	for _, to := range []string{"", "ade", "Ade <ade@example.test>", "ade@example.test\r\nBcc: other@example.test", "a@example.test, b@example.test"} {
		if _, err := compose(ports.Email{To: to}, time.Now()); err == nil {
			t.Errorf("the recipient %q was accepted", to)
		}
	}
}
