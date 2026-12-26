package contracttest

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/swift-lab/swift-lab/services/core/internal/generated/schema"
)

// Reading a Blueprint into the generated types and writing it again must lose and add nothing.
func TestBlueprintRoundTrip(t *testing.T) {
	body, err := os.ReadFile("/workspace/contracts/samples/blueprint-order-to-cash.json")
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}
	var blueprint schema.Blueprint
	if err := json.Unmarshal(body, &blueprint); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	encoded, err := json.Marshal(blueprint)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var want, got any
	if err := json.Unmarshal(body, &want); err != nil {
		t.Fatalf("unmarshal sample: %v", err)
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("unmarshal result: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the Blueprint changed:\n%s", encoded)
	}
}
