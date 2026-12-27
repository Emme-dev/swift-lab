package main

import (
	"testing"
	"uuid"
)

func TestOnlyConfiguredOperatorsAreAccepted(t *testing.T) {
	first, second := uuid.New(), uuid.New()
	configured := first.String() + ", " + second.String()
	for _, id := range []uuid.UUID{first, second} {
		if got, err := findOperator(configured, id.String()); got != id || err != nil {
			t.Errorf("%s was refused: %v", id, err)
		}
	}
	for name, test := range map[string]struct{ configured, given string }{
		"an unknown ID":      {configured, uuid.New().String()},
		"no ID":              {configured, ""},
		"the empty ID":       {configured, uuid.Nil().String()},
		"a broken list":      {configured + ",", first.String()},
		"an empty ID listed": {uuid.Nil().String(), uuid.Nil().String()},
		"an empty list":      {"", first.String()},
	} {
		if _, err := findOperator(test.configured, test.given); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
