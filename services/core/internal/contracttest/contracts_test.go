// Package contracttest checks behaviour that the generated contract types must keep.
package contracttest

import (
	"encoding/json"
	"testing"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/api"
	"github.com/swift-lab/swift-lab/services/core/internal/generated/apipayments"
)

func TestNullableKeepsThreeStatesApart(t *testing.T) {
	type patch struct {
		Target api.Nullable[float64] `json:"target,omitempty"`
	}
	target := 95.5
	tests := []struct {
		name  string
		body  string
		isSet bool
		value *float64
	}{
		{name: "not sent", body: `{}`},
		{name: "cleared", body: `{"target":null}`, isSet: true},
		{name: "value", body: `{"target":95.5}`, isSet: true, value: &target},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got patch
			if err := json.Unmarshal([]byte(test.body), &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if got.Target.IsSet() != test.isSet {
				t.Errorf("IsSet() = %v, want %v", got.Target.IsSet(), test.isSet)
			}
			value := got.Target.Value()
			if (value == nil) != (test.value == nil) || (value != nil && *value != *test.value) {
				t.Errorf("Value() = %v, want %v", value, test.value)
			}
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(encoded) != test.body {
				t.Errorf("round trip = %s, want %s", encoded, test.body)
			}
		})
	}
}

func TestNullableRefusesWrongType(t *testing.T) {
	var got struct {
		BranchID api.Nullable[string] `json:"branchId"`
	}
	if err := json.Unmarshal([]byte(`{"branchId":7}`), &got); err == nil {
		t.Fatal("a number was accepted as text")
	}
}

func TestPaymentAmountsKeepWholeKobo(t *testing.T) {
	const kobo = 9007199254740993 // Above the range a float64 can hold exactly.
	body, err := json.Marshal(apipayments.PaymentAmount{AmountKobo: kobo, Currency: "NGN"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got apipayments.PaymentAmount
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.AmountKobo != kobo {
		t.Errorf("amount = %d, want %d", got.AmountKobo, int64(kobo))
	}
}
