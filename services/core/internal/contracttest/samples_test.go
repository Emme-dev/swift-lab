package contracttest

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const contracts = "/workspace/contracts/"

// loadSchema compiles one contract. Contracts may refer to each other, so all of them are added.
func loadSchema(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	var id string
	err := filepath.WalkDir(contracts+"json-schema", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".json" {
			return err
		}
		document := parse(t, readFile(t, path))
		documentID := document.(map[string]any)["$id"].(string)
		if entry.Name() == name+".json" {
			id = documentID
		}
		return compiler.AddResource(documentID, document)
	})
	if err != nil {
		t.Fatalf("load contracts: %v", err)
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatalf("compile %s: %v", name, err)
	}
	return schema
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	return body
}

func parse(t *testing.T, body []byte) any {
	t.Helper()
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("parse JSON: %v", err)
	}
	return document
}

func TestSamplesMatchTheContracts(t *testing.T) {
	for _, test := range []struct{ sample, schema string }{
		{"blueprint-order-to-cash", "blueprint"},
		{"message-agent-task-requested", "envelope"},
		{"message-agent-task-requested", "agent.task.requested"},
		{"message-notify-user", "envelope"},
		{"message-notify-user", "notify.user"},
	} {
		t.Run(test.sample+" as "+test.schema, func(t *testing.T) {
			schema := loadSchema(t, test.schema)
			document := parse(t, readFile(t, contracts+"samples/"+test.sample+".json"))
			if err := schema.Validate(document); err != nil {
				t.Errorf("the sample was refused: %v", err)
			}
			document.(map[string]any)["unexpected"] = true
			if schema.Validate(document) == nil {
				t.Error("an unknown field was accepted")
			}
		})
	}
}

func TestMessageWithAWrongIDIsRefused(t *testing.T) {
	message := parse(t, readFile(t, contracts+"samples/message-notify-user.json")).(map[string]any)
	message["tenantId"] = "not-an-id"
	if loadSchema(t, "envelope").Validate(message) == nil {
		t.Error("a malformed tenant ID was accepted")
	}
}
