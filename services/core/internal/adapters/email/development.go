// Package email sends messages to people.
package email

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"time"

	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

// ErrOnlyForDevelopment means that the test inbox was chosen outside development.
var ErrOnlyForDevelopment = errors.New("the development inbox works only in development")

const (
	from    = "no-reply@swiftlab.example"
	timeout = 10 * time.Second
)

// Development puts every message in a local test inbox, without encryption. Phase 18 adds a real
// provider.
type Development struct{ address string }

// NewDevelopment refuses any environment except "development".
func NewDevelopment(environment, address string) (*Development, error) {
	if environment != "development" {
		return nil, ErrOnlyForDevelopment
	}
	return &Development{address}, nil
}

// Send delivers one message.
func (d *Development) Send(ctx context.Context, email ports.Email) (err error) {
	message, err := compose(email, time.Now())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", d.address)
	if err != nil {
		return fmt.Errorf("connect to the test inbox: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return errors.Join(fmt.Errorf("set a time limit: %w", err), conn.Close())
		}
	}
	host, _, err := net.SplitHostPort(d.address)
	if err != nil {
		return errors.Join(fmt.Errorf("read the test inbox address: %w", err), conn.Close())
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return errors.Join(fmt.Errorf("greet the test inbox: %w", err), conn.Close())
	}
	if err := deliver(client, email.To, message); err != nil {
		return errors.Join(fmt.Errorf("send email: %w", err), client.Close())
	}
	return client.Quit()
}

func deliver(client *smtp.Client, to string, message []byte) error {
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(message); err != nil {
		return err
	}
	return body.Close()
}

// The address and subject become headers, so neither may add a line of its own.
func compose(email ports.Email, now time.Time) ([]byte, error) {
	to, err := mail.ParseAddress(email.To)
	if err != nil || to.Address != email.To {
		return nil, errors.New("the recipient is not a plain email address")
	}
	var message bytes.Buffer
	fmt.Fprintf(&message, "From: Swift Lab <%s>\r\nTo: <%s>\r\nSubject: %s\r\nDate: %s\r\n",
		from, to.Address, mime.QEncoding.Encode("utf-8", email.Subject), now.Format(time.RFC1123Z))
	message.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n" +
		"Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	body := quotedprintable.NewWriter(&message)
	if _, err := body.Write([]byte(email.Text)); err != nil {
		return nil, fmt.Errorf("encode email: %w", err)
	}
	if err := body.Close(); err != nil {
		return nil, fmt.Errorf("encode email: %w", err)
	}
	return message.Bytes(), nil
}
