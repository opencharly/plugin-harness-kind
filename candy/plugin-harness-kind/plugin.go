// Package harnesskind serves the kinds `skill`, `hook`, `marketplace` and `doc`. `resolve` answers a
// node's body as its resolved value, and `validate` checks the rules a schema cannot express:
// D-VAL-27 and D-VAL-29 for a skill, D-VAL-28 for a marketplace.
//
// One server serves them in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package harnesskind

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// module is the Go module that serves the plugin.
const module = "github.com/opencharly/plugin-harness-kind/candy/plugin-harness-kind"

// definition names the body of each kind in schema/ (D-SCH-10).
var definition = map[string]string{"skill": "#Skill", "hook": "#Hook", "marketplace": "#Marketplace", "doc": "#Doc"}

//go:embed schema cue.mod
var schemaFS embed.FS

// composed is the plugin's schema. Calls that run at once share it: a CUE value never changes.
var composed = sync.OnceValues(func() (*sdk.SchemaValidator, error) { return sdk.NewSchemaValidator(schemaFS, "schema") })

// NewMeta is the plugin's `describe` answer: its module and the methods of its four keys (D-PROTO-5).
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: module}
	d.Method.Kind = map[string][]spec.Word{}
	for word := range definition {
		d.Method.Kind[word] = []spec.Word{"resolve", "validate"}
	}
	return sdk.NewMeta(d)
}

// server answers `describe` through sdk.Meta, which refuses every method the plugin does not serve.
type server struct{ *sdk.Meta }

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// CLIMain refuses: a kind has no command line.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-harness-kind: a kind has no command line (asked with %q)\n", args)
	return 2
}

// Resolve answers the node's body, linked and with its defaults, as its value, and the digest of that value.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	var node spec.NodeInput
	call, _, err := receive(in.GetHeaderJson(), "#NodeInput", in.GetResolve(), &node, &node.Body)
	if err != nil {
		return &pb.ResolveOutput{ErrorJson: invalid(err, node.Identity), CallId: call}, nil
	}
	value, err := json.Marshal(node.Body)
	if err != nil {
		return nil, fmt.Errorf("encode the value of %s: %w", node.Identity, err)
	}
	digest, err := storekit.DigestOf(value)
	if err != nil {
		return nil, fmt.Errorf("digest the value of %s: %w", node.Identity, err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: node.Body, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("encode the answer for %s: %w", node.Identity, err)
	}
	return &pb.ResolveOutput{Resolve: out, CallId: call}, nil
}

// Validate answers a diagnostic for each rule the node breaks (D-ROLE-8).
func (server) Validate(_ context.Context, in *pb.ValidateInput) (*pb.ValidateOutput, error) {
	var node spec.ValidateInput
	call, word, err := receive(in.GetHeaderJson(), "#ValidateInput", in.GetValidate(), &node, &node.Body)
	if err != nil {
		return &pb.ValidateOutput{ErrorJson: invalid(err, node.Identity), CallId: call}, nil
	}
	var broken []string
	switch word {
	case "skill":
		broken, err = skillRules(node)
	case "marketplace":
		broken, err = bundleRule(node)
	}
	if err != nil {
		return &pb.ValidateOutput{ErrorJson: invalid(err, node.Identity), CallId: call}, nil
	}
	answer := spec.ValidateOutput{Diagnostic: []spec.Diagnostic{}}
	for _, message := range broken {
		answer.Diagnostic = append(answer.Diagnostic, spec.Diagnostic{Severity: spec.SeverityError, Path: string(node.Identity), Message: message})
	}
	out, err := json.Marshal(answer)
	if err != nil {
		return nil, fmt.Errorf("encode the diagnostics of %s: %w", node.Identity, err)
	}
	return &pb.ValidateOutput{Validate: out, CallId: call}, nil
}

// receive reads one call: its header, its input under the contract's definition, and the node's body
// under the definition of the kind the header names (D-PROTO-6). A field of the input it does not know
// is one a later contract added (D-PLUG-9). It answers the call's id and the word.
func receive(headerJSON []byte, input string, payload []byte, node any, body *spec.Opaque) (call, word string, err error) {
	var header spec.CallHeader
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return "", "", fmt.Errorf("#CallHeader: %w", err)
	}
	call = string(header.CallID)
	word, ok := strings.CutPrefix(string(header.Key), "kind:")
	if !ok || definition[word] == "" {
		return call, "", fmt.Errorf("the key %q is not a kind this plugin serves", header.Key)
	}
	if err := json.Unmarshal(payload, node); err != nil {
		return call, word, fmt.Errorf("%s: %w", input, err)
	}
	if err := sdk.ValidateGenerated(input, node); err != nil {
		return call, word, err
	}
	return call, word, validBody(word, *body)
}

// validBody holds a body to the definition of its kind.
func validBody(word string, body spec.Opaque) error {
	schema, err := composed()
	if err != nil {
		return err
	}
	return schema.Validate(definition[word], body)
}

// decode reads a body into its kind's Go type.
func decode(body spec.Opaque, into any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

// invalid is the error of a message this plugin cannot take (D-PROTO-7).
func invalid(err error, identity spec.Ref) []byte {
	raw, _ := json.Marshal(spec.Error{Code: "invalid", Message: spec.Text(err.Error()), Identity: identity})
	return raw
}
