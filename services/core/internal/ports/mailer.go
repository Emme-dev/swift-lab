package ports

import "context"

// Email is a plain text message to one person. The text may hold a secret link, so never log it.
type Email struct{ To, Subject, Text string }

// Mailer sends email. Call it only after the change that the email is about has been saved.
type Mailer interface {
	Send(ctx context.Context, email Email) error
}
