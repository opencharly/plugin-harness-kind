package harnesskind

// plugin_test.go — the provider's coverage for the `doc` kind: Describe advertises the
// word with its served #DocInput, an OpLoad round-trips an authored body through the core
// spec.Doc type, and an unknown word still errors. Each fails without its half of the
// provider: the capability line in NewMeta, the "doc" case in Invoke, the default branch.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// TestMetaDescribeAdvertisesDocKind — the meta layer advertises the doc kind word with its
// served #DocInput (fails when the capability line leaves NewMeta, or schema/doc.cue leaves
// the embedded FS).
func TestMetaDescribeAdvertisesDocKind(t *testing.T) {
	resp, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if !strings.Contains(resp.GetSchemaCue(), "#DocInput") {
		t.Fatal("Describe: the served schema does not define #DocInput (schema/doc.cue missing from the embed?)")
	}
	var doc *pb.ProvidedCapability
	for _, c := range resp.GetProvided() {
		if c.GetClass() == "kind" && c.GetWord() == "doc" {
			doc = c
		}
		if c.GetClass() == "kind" && c.GetWord() == "docs" {
			t.Fatal(`Describe: the kind word "docs" is advertised; the documentation kind is "doc"`)
		}
	}
	if doc == nil {
		t.Fatal(`Describe: kind word "doc" is not advertised`)
	}
	if got, want := doc.GetInputDef(), "#DocInput"; got != want {
		t.Fatalf("Describe: doc InputDef = %q, want %q", got, want)
	}
}

// TestInvokeLoadDocRoundTrip — an OpLoad on the doc word decodes the authored body into the
// core spec.Doc and re-marshals it canonically (fails when the "doc" case leaves Invoke).
func TestInvokeLoadDocRoundTrip(t *testing.T) {
	body := `{"description":"The generated half of the site.","release_repo":["opencharly/plugin-gh"],"projection":["registry","recipe"],"hand_authored":["dock","forge"],"landing":"README.md"}`
	reply, err := NewProvider().Invoke(context.Background(), &pb.InvokeRequest{
		Op: sdk.OpLoad, Reserved: "doc", Class: "kind", ParamsJson: []byte(body),
	})
	if err != nil {
		t.Fatalf("OpLoad doc: %v", err)
	}
	var got spec.Doc
	if err := json.Unmarshal(reply.GetResultJson(), &got); err != nil {
		t.Fatalf("OpLoad doc: decode the reply into spec.Doc: %v", err)
	}
	if got.Description != "The generated half of the site." {
		t.Errorf("description = %q", got.Description)
	}
	if len(got.ReleaseRepo) != 1 || got.ReleaseRepo[0] != "opencharly/plugin-gh" {
		t.Errorf("release_repo = %v", got.ReleaseRepo)
	}
	if len(got.Projection) != 2 || got.Projection[0] != "registry" || got.Projection[1] != "recipe" {
		t.Errorf("projection = %v", got.Projection)
	}
	if len(got.HandAuthored) != 2 || got.HandAuthored[0] != "dock" || got.HandAuthored[1] != "forge" {
		t.Errorf("hand_authored = %v", got.HandAuthored)
	}
	if got.Landing != "README.md" {
		t.Errorf("landing = %q", got.Landing)
	}
}

// TestInvokeLoadDocsWordErrors — `docs` is not a word this provider serves, so an authored
// `docs:` node fails at load instead of reaching a consumer.
func TestInvokeLoadDocsWordErrors(t *testing.T) {
	if _, err := NewProvider().Invoke(context.Background(), &pb.InvokeRequest{
		Op: sdk.OpLoad, Reserved: "docs", Class: "kind", ParamsJson: []byte("{}"),
	}); err == nil {
		t.Fatal(`OpLoad docs: a word this provider does not serve was accepted`)
	}
}

// TestInvokeUnknownWordErrors — the unknown-word error contract stays intact
// (control: the doc case must not have loosened the default branch).
func TestInvokeUnknownWordErrors(t *testing.T) {
	reply, err := NewProvider().Invoke(context.Background(), &pb.InvokeRequest{
		Op: sdk.OpLoad, Reserved: "nosuchword", ParamsJson: []byte("{}"),
	})
	if err == nil {
		t.Fatal("OpLoad nosuchword: expected error, got nil")
	}
	if reply != nil {
		t.Fatalf("OpLoad nosuchword: expected nil reply, got %v", reply)
	}
	if !strings.Contains(err.Error(), `"nosuchword"`) {
		t.Fatalf("OpLoad nosuchword: error should name the unknown word, got: %v", err)
	}
	t.Logf("OpLoad unknown word: %v", err)
}
