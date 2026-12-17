package harnesskind

// validate_test.go — the validate row of the four harness kinds: the reply is #ValidateOutput
// (diagnostics only, the body is never mutated). A contract-shaped body returns no diagnostic;
// a body that does not decode under its word's contract type is an error diagnostic naming the
// word and the node; a word the plugin does not serve is refused from the call header.

import (
	"context"
	"encoding/json"
	"testing"

	pb "github.com/opencharly/spec/proto"
)

// validateCall frames one `validate` call the way the transport does: the node as #NodeInput
// JSON and the call header whose registry key names the word. It returns the diagnostics.
func validateCall(t *testing.T, word string, body any) (int, error) {
	t.Helper()
	node, err := json.Marshal(map[string]any{"identity": "fixture", "body": body})
	if err != nil {
		t.Fatalf("encoding the node: %v", err)
	}
	header := []byte(`{"call_id":"test-call","key":"kind:` + word + `","deadline":"1m","grace":"10s"}`)
	reply, err := NewServer().Validate(context.Background(), &pb.ValidateInput{Validate: node, HeaderJson: header})
	if err != nil {
		return 0, err
	}
	var got struct {
		Diagnostic []struct {
			Severity string `json:"severity"`
			Message  string `json:"message"`
		} `json:"diagnostic"`
	}
	if err := json.Unmarshal(reply.GetValidate(), &got); err != nil {
		t.Fatalf("decoding the reply: %v", err)
	}
	return len(got.Diagnostic), nil
}

// TestValidateAcceptsEachWord — each of the four words accepts its DESIGN-shaped node with no
// diagnostic.
func TestValidateAcceptsEachWord(t *testing.T) {
	for _, tc := range []struct {
		word string
		body map[string]any
	}{
		{"skill", map[string]any{"description": "d", "family": "core", "owner": "charly"}},
		{"hook", map[string]any{"description": "d", "event": "pre_tool_use", "language": "sh", "wire": true}},
		{"marketplace", map[string]any{"description": "d", "family": map[string]any{"core": map[string]any{"category": "development"}}}},
		{"doc", map[string]any{"description": "d", "projection": []any{"cli"}}},
	} {
		t.Run(tc.word, func(t *testing.T) {
			n, err := validateCall(t, tc.word, tc.body)
			if err != nil {
				t.Fatalf("validate %s: %v", tc.word, err)
			}
			if n != 0 {
				t.Fatalf("validate %s returned %d diagnostic(s) for a contract-shaped node", tc.word, n)
			}
		})
	}
}

// TestValidateReportsAnUndecodableBody — a body that does not decode under its word's contract
// type is an error diagnostic, not a transport failure and not a silent pass.
func TestValidateReportsAnUndecodableBody(t *testing.T) {
	for _, tc := range []struct {
		word string
		body map[string]any
	}{
		{"skill", map[string]any{"description": "d", "family": []string{"core"}}},
		{"hook", map[string]any{"description": "d", "event": "pre_tool_use", "wire": "yes"}},
		{"marketplace", map[string]any{"description": "d", "family": "core"}},
		{"doc", map[string]any{"description": "d", "projection": "cli"}},
	} {
		t.Run(tc.word, func(t *testing.T) {
			n, err := validateCall(t, tc.word, tc.body)
			if err != nil {
				t.Fatalf("validate %s returned a transport error: %v", tc.word, err)
			}
			if n == 0 {
				t.Fatalf("validate %s accepted a body that does not decode under its contract type", tc.word)
			}
		})
	}
}

// TestValidateRefusesUnknownWord — the validate row refuses a header key naming a word the plugin
// does not serve, naming it.
func TestValidateRefusesUnknownWord(t *testing.T) {
	node := []byte(`{"identity":"fixture","body":{}}`)
	header := []byte(`{"call_id":"test-call","key":"kind:nosuchword","deadline":"1m","grace":"10s"}`)
	if _, err := NewServer().Validate(context.Background(), &pb.ValidateInput{Validate: node, HeaderJson: header}); err == nil {
		t.Fatal("validate accepted a word this plugin does not serve")
	}
}
