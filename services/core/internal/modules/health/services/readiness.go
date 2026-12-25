package services

import (
	"context"
	"errors"
)

type Database interface {
	Ping(context.Context) error
}

type MessageBus interface {
	IsConnected() bool
}

type Readiness struct {
	database Database
	message  MessageBus
}

func NewReadiness(database Database, message MessageBus) Readiness {
	return Readiness{database: database, message: message}
}

func (r Readiness) Check(ctx context.Context) error {
	if err := r.database.Ping(ctx); err != nil {
		return err
	}
	if !r.message.IsConnected() {
		return errors.New("message bus is disconnected")
	}
	return nil
}
