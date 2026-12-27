package ports

import (
	"context"
	"errors"
)

// ErrIdentityRefused means that the provider answered, but did not prove who the person is.
var ErrIdentityRefused = errors.New("the provider did not confirm the person")

// SignInSecrets protect one sign-in at a provider. Each is random and used once.
type SignInSecrets struct {
	// State ties the return to the browser that started. Nonce ties the provider's answer to this
	// sign-in. Only someone with the Verifier can use the code.
	State, Nonce, Verifier string
}

// IdentityProvider lets a person prove who they are at Google or Microsoft.
type IdentityProvider interface {
	// Address is where the browser continues.
	Address(ctx context.Context, secrets SignInSecrets) (string, error)
	// Identify returns the provider's permanent ID for the person who came back with a code.
	Identify(ctx context.Context, code string, secrets SignInSecrets) (string, error)
}
