package harnesskind

// validate_test.go — the validate row of the four harness kinds: the reply is #ValidateOutput
// (diagnostics only, the body is never mutated). A contract-shaped body returns no diagnostic;
// a body that does not decode under its word's contract type is an error diagnostic naming the
// word and the node; a word the plugin does not serve is refused from the call header.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	pb "github.com/opencharly/spec/proto"
)

// validateCall frames one `validate` call the way the transport does and returns the number of
// diagnostics.
func validateCall(t *testing.T, word string, body any) (int, error) {
	t.Helper()
	msgs, err := validateMessages(t, word, body)
	return len(msgs), err
}

// validateMessages frames one `validate` call the way the transport does: the node as #NodeInput
// JSON and the call header whose registry key names the word. It returns the diagnostics' messages.
func validateMessages(t *testing.T, word string, body any) ([]string, error) {
	t.Helper()
	node, err := json.Marshal(map[string]any{"identity": "fixture", "body": body})
	if err != nil {
		t.Fatalf("encoding the node: %v", err)
	}
	header := []byte(`{"call_id":"test-call","key":"kind:` + word + `","deadline":"1m","grace":"10s"}`)
	reply, err := NewServer().Validate(context.Background(), &pb.ValidateInput{Validate: node, HeaderJson: header})
	if err != nil {
		return nil, err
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
	msgs := make([]string, 0, len(got.Diagnostic))
	for _, d := range got.Diagnostic {
		msgs = append(msgs, d.Message)
	}
	return msgs, nil
}

// TestValidateAcceptsEachWord — each of the four words accepts its DESIGN-shaped node with no
// diagnostic.
func TestValidateAcceptsEachWord(t *testing.T) {
	for _, tc := range []struct {
		word string
		body map[string]any
	}{
		{"skill", map[string]any{"description": "d", "location": ".agents/skills/s/SKILL.md", "family": "core", "owner": "charly"}},
		{"hook", map[string]any{"description": "d", "location": ".agents/hooks/g.sh", "event": "pre_tool_use", "wire": true}},
		{"marketplace", map[string]any{"description": "d", "caption": "C", "imprint": "c-marketplace", "keeper": "k", "codebase": "o/m", "license": "MIT", "family": map[string]any{"core": map[string]any{"bundle": "c-core", "category": "development"}}}},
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

// TestValidateRefusesASharedBundle — D-VAL-28: two families of one marketplace that install as one
// bundle are an error diagnostic naming both; distinct bundles are none.
func TestValidateRefusesASharedBundle(t *testing.T) {
	base := map[string]any{"description": "d", "caption": "C", "imprint": "c-marketplace", "keeper": "k", "codebase": "o/m", "license": "MIT"}
	with := func(fam map[string]any) map[string]any {
		m := map[string]any{"family": fam}
		for k, v := range base {
			m[k] = v
		}
		return m
	}
	n, err := validateCall(t, "marketplace", with(map[string]any{
		"core":  map[string]any{"bundle": "charly-core"},
		"build": map[string]any{"bundle": "charly-core"},
		"tools": map[string]any{"bundle": "charly-tools"},
	}))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if n != 1 {
		t.Errorf("two families sharing bundle charly-core gave %d diagnostics, want 1", n)
	}
	msg, err := validateMessages(t, "marketplace", with(map[string]any{
		"core":  map[string]any{"bundle": "charly-core"},
		"build": map[string]any{"bundle": "charly-core"},
	}))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(msg) != 1 || !strings.Contains(msg[0], "build, core") || !strings.Contains(msg[0], `"charly-core"`) {
		t.Errorf("the diagnostic does not name the two families and their bundle: %q", msg)
	}
	if n, err := validateCall(t, "marketplace", with(map[string]any{
		"core":  map[string]any{"bundle": "charly-core"},
		"build": map[string]any{"bundle": "charly-build"},
	})); err != nil || n != 0 {
		t.Errorf("distinct bundles gave %d diagnostics (%v), want none", n, err)
	}
}
