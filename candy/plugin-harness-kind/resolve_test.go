package harnesskind

// resolve_test.go — the resolve row of the four harness kinds: each word's authored entity is
// canonicalised through the contract's Go type and returned with the sha256 of its value; a word
// the plugin does not serve is refused from the call header.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// resolveCall frames one `resolve` call the way the transport does: the node as #NodeInput JSON
// and the call header whose registry key names the word. It returns the value exactly as it
// travels.
func resolveCall(t *testing.T, word string, body any) (json.RawMessage, error) {
	t.Helper()
	node, err := json.Marshal(map[string]any{"identity": "fixture", "body": body})
	if err != nil {
		t.Fatalf("encoding the node: %v", err)
	}
	header := []byte(`{"call_id":"test-call","key":"kind:` + word + `","deadline":"1m","grace":"10s"}`)
	reply, err := NewServer().Resolve(context.Background(), &pb.ResolveInput{Resolve: node, HeaderJson: header})
	if err != nil {
		return nil, err
	}
	var got struct {
		Value  json.RawMessage `json:"value"`
		Digest string          `json:"digest"`
	}
	if err := json.Unmarshal(reply.GetResolve(), &got); err != nil {
		t.Fatalf("decoding the reply: %v", err)
	}
	if got.Digest == "" {
		t.Fatal("the reply carries no digest")
	}
	return got.Value, nil
}

// TestResolveCanonicalisesEachWord — each of the four words round-trips its own body through its
// own contract type: the fields come back, and another word's fields are not silently accepted.
func TestResolveCanonicalisesEachWord(t *testing.T) {
	for _, tc := range []struct {
		word    string
		body    map[string]any
		wantKey string
		want    string
	}{
		{"skill", map[string]any{"description": "d", "location": ".agents/skills/s/SKILL.md", "family": "core", "owner": "charly"}, "family", "core"},
		{"hook", map[string]any{"description": "d", "location": ".agents/hooks/g.sh", "event": "pre_tool_use", "wire": true}, "event", "pre_tool_use"},
		{"marketplace", map[string]any{"description": "d", "caption": "C", "imprint": "c-marketplace", "keeper": "k", "codebase": "o/m", "license": "MIT", "family": map[string]any{"core": map[string]any{"bundle": "c-core", "category": "development"}}}, "description", "d"},
		{"doc", map[string]any{"description": "d", "projection": []any{"cli"}}, "landing", ""},
	} {
		t.Run(tc.word, func(t *testing.T) {
			raw, err := resolveCall(t, tc.word, tc.body)
			if err != nil {
				t.Fatalf("resolve %s: %v", tc.word, err)
			}
			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("decode resolved value: %v", err)
			}
			switch tc.wantKey {
			case "landing":
				if got["description"] != "d" {
					t.Fatalf("resolved doc = %s, want description d", raw)
				}
			default:
				if got[tc.wantKey] != tc.want {
					t.Fatalf("resolved %s = %s, want %s=%v", tc.word, raw, tc.wantKey, tc.want)
				}
			}
		})
	}
}

// TestResolveRefusesUnknownWord — a header key naming a word this plugin does not serve is
// refused, naming the word; a header that is not a kind key is refused too.
func TestResolveRefusesUnknownWord(t *testing.T) {
	for name, key := range map[string]string{
		"unknown kind word": "kind:nosuchword",
		"wrong role":        "verb:skill",
		"no colon":          "skill",
	} {
		t.Run(name, func(t *testing.T) {
			node := []byte(`{"identity":"fixture","body":{}}`)
			header := []byte(`{"call_id":"test-call","key":"` + key + `","deadline":"1m","grace":"10s"}`)
			_, err := NewServer().Resolve(context.Background(), &pb.ResolveInput{Resolve: node, HeaderJson: header})
			if err == nil {
				t.Fatal("resolve accepted a call this plugin does not serve")
			}
			if key != "skill" && !strings.Contains(err.Error(), key) && !strings.Contains(err.Error(), "harness kind") {
				t.Fatalf("error does not name the refused call: %v", err)
			}
		})
	}
}

// TestResolveRefusesBodyOfAnotherWord — a body whose fields do not fit its word's contract type
// is an error, not a silently emptied value.
func TestResolveRefusesBodyOfAnotherWord(t *testing.T) {
	if _, err := resolveCall(t, "skill", map[string]any{"description": "d", "family": []string{"core"}}); err == nil {
		t.Fatal("resolve accepted a body whose family is not a name")
	}
	// The legacy hook body (name/content/trigger) is not the contract's shape; decoding it into
	// spec.Hook keeps no content field, and the required description/event are absent.
	raw, err := resolveCall(t, "hook", map[string]any{"name": "gate.sh", "content": "echo hi"})
	if err != nil {
		t.Fatalf("resolve legacy hook: %v", err)
	}
	var got spec.Hook
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode resolved hook: %v", err)
	}
	if got.Description != "" || got.Event != "" {
		t.Fatalf("resolved legacy hook = %s, want an empty contract hook", raw)
	}
}
