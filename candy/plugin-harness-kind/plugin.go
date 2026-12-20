// Package harnesskind is charly's harness-surface plugin KIND: the kind words `skill`, `hook`,
// `marketplace` and `doc`, served over the method table. Each word's `resolve` row returns the
// node's resolved value — its canonical schema document, decoded through the contract's own Go
// type — and its digest; each word's `validate` row answers `#ValidateOutput` with diagnostics.
// Usable COMPILED-IN (NewServer via plugins_generated.go) OR served OUT-OF-PROCESS by the
// cmd/serve shim.
package harnesskind

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewMeta returns the shared describe half of this plugin's CharlyServer: its FOUR kind
// capabilities — each with the contract definition its `plugin_input` gate compiles — and the
// CUE module that imports those definitions from `github.com/opencharly/spec/schema` (D-SCH-2).
//
// The word is not implied by the plugin: a multi-word provider learns it from the call header's
// registry key (see servedWord), which is why serving four kinds needs a case there and not only
// a row here.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta([]sdk.ProvidedCapability{
		{Class: "kind", Word: "skill", InputDef: "#SkillInput", Validates: true},
		{Class: "kind", Word: "hook", InputDef: "#HookInput", Validates: true},
		{Class: "kind", Word: "marketplace", InputDef: "#MarketplaceInput", Validates: true},
		{Class: "kind", Word: "doc", InputDef: "#DocInput", Validates: true},
	}, schemaFS)
}

// server serves the rows of the `kind` role this plugin provides. sdk.Meta answers `describe`
// (the capabilities this candy declares and the CUE source that validates each word's input) and
// embeds pb.UnimplementedCharlyServer, so every row this plugin does not serve refuses loudly
// instead of panicking.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor a per-plugin cmd/serve passes to
// transport.Main, and the one a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Resolve answers the `resolve` row for the words this candy declares. The host sends one node —
// its identity, its body under the kind's schema with its defaults already applied, and its
// linked references — plus the call header, whose `key` is the registry key `<role>:<word>` that
// names which of the four words this call is for.
//
// The reply is `{value, digest}` (DESIGN.cue, #ResolveOutput): the node's resolved value is the
// word's own schema document, canonicalised by round-tripping it through the word's Go type so a
// key the schema does not carry cannot survive, and the digest is the sha256 content address of
// the value exactly as it travels. The word decides the Go type, because each word's body has
// its own fields and decoding one word's body into another's type would silently drop them.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	word, err := servedWord(in.GetHeaderJson())
	if err != nil {
		return nil, err
	}
	var node spec.NodeInput
	if len(in.GetResolve()) > 0 {
		if err := json.Unmarshal(in.GetResolve(), &node); err != nil {
			return nil, fmt.Errorf("%s kind: decode node: %w", word, err)
		}
	}
	value, err := resolvedValue(word, node.Body)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	// The value travels inside #ResolveOutput as an opaque object, and the digest is the sha256 of
	// exactly the bytes it occupies there: encoding/json sorts a map's keys, so the value's own
	// marshal and its bytes inside the reply are the same.
	var carried spec.Opaque
	if err := json.Unmarshal(raw, &carried); err != nil {
		return nil, fmt.Errorf("%s kind: decode resolved value: %w", word, err)
	}
	valueBytes, err := json.Marshal(carried)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal resolved value: %w", word, err)
	}
	digest, err := storekit.DigestOf(valueBytes)
	if err != nil {
		return nil, fmt.Errorf("%s kind: digest resolved value: %w", word, err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: carried, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal reply: %w", word, err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

// Validate answers the `validate` row for the words this candy declares. The input is #NodeInput
// and the reply is #ValidateOutput — diagnostics only, the body is never mutated (DESIGN §12.2).
//
// This row decodes a #NodeInput, and its checks are the ones that data alone can decide:
//   - the word's typed contract: the body must decode under its word's Go type (spec.Skill,
//     spec.Hook, spec.Marketplace, spec.Doc), and a body that does not is an error diagnostic
//     naming the node and the word;
//   - D-VAL-28, for a marketplace: each family installs as its own `bundle`, and families that
//     share one are an error diagnostic naming them.
//
// D-VAL-27 and D-VAL-29, both the `skill` kind's, need what a `#ValidateInput` (D-ROLE-8) carries
// beyond a `#NodeInput`: the repository root of the node's document, the other skill nodes and the
// stacks. This row checks neither.
func (server) Validate(_ context.Context, in *pb.ValidateInput) (*pb.ValidateOutput, error) {
	word, err := servedWord(in.GetHeaderJson())
	if err != nil {
		return nil, err
	}
	var node spec.NodeInput
	if len(in.GetValidate()) > 0 {
		if err := json.Unmarshal(in.GetValidate(), &node); err != nil {
			return nil, fmt.Errorf("%s kind: decode node: %w", word, err)
		}
	}
	var diags []spec.Diagnostic
	value, derr := resolvedValue(word, node.Body)
	if derr != nil {
		diags = append(diags, spec.Diagnostic{
			Severity: spec.SeverityError,
			Path:     string(node.Identity),
			Message:  fmt.Sprintf("%s %q carries no %s body: %v", word, node.Identity, word, derr),
		})
	}
	if m, ok := value.(spec.Marketplace); ok {
		diags = append(diags, sharedBundles(string(node.Identity), m)...)
	}
	reply, err := json.Marshal(struct {
		Diagnostic []spec.Diagnostic `json:"diagnostic"`
	}{Diagnostic: diags})
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal reply: %w", word, err)
	}
	return &pb.ValidateOutput{Validate: reply}, nil
}

// sharedBundles is D-VAL-28: each family of a marketplace installs as its own `bundle`. Two
// families sharing one would install under one `/<bundle>:` and overwrite each other, so each
// bundle that more than one family names is an error diagnostic naming those families.
func sharedBundles(identity string, m spec.Marketplace) []spec.Diagnostic {
	byBundle := map[string][]string{}
	for family, f := range m.Family {
		byBundle[string(f.Bundle)] = append(byBundle[string(f.Bundle)], family)
	}
	bundles := make([]string, 0, len(byBundle))
	for b, fams := range byBundle {
		if len(fams) > 1 {
			bundles = append(bundles, b)
		}
	}
	sort.Strings(bundles)
	diags := make([]spec.Diagnostic, 0, len(bundles))
	for _, b := range bundles {
		fams := byBundle[b]
		sort.Strings(fams)
		diags = append(diags, spec.Diagnostic{
			Severity: spec.SeverityError,
			Path:     identity,
			Message:  fmt.Sprintf("marketplace %q: families %s all install as bundle %q (D-VAL-28)", identity, strings.Join(fams, ", "), b),
		})
	}
	return diags
}

// resolvedValue decodes an authored body into the word's own type and returns it as that type,
// so the caller marshals the canonical form of the word's schema.
func resolvedValue(word string, body spec.Opaque) (any, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%s kind: marshal body: %w", word, err)
	}
	switch word {
	case "skill":
		return decodeAs[spec.Skill](word, raw)
	case "hook":
		return decodeAs[spec.Hook](word, raw)
	case "marketplace":
		return decodeAs[spec.Marketplace](word, raw)
	case "doc":
		return decodeAs[spec.Doc](word, raw)
	}
	return nil, fmt.Errorf("harness kind: the call names no word this plugin serves (%q)", word)
}

// decodeAs is one decode for every word: the words differ ONLY by type, so writing the decode
// four times invites exactly the drift the parity tests exist to catch. The word is threaded
// through for the error prefix only.
func decodeAs[T any](word string, raw []byte) (T, error) {
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, fmt.Errorf("%s kind: decode body: %w", word, err)
	}
	return v, nil
}

// servedWord reads the call header's registry key and returns its word. The header is JSON on the
// wire (`{call_id, key, deadline, grace}`); sdk keeps its own decoded copy unexported, so the
// plugin decodes the bytes it was sent.
func servedWord(headerJSON []byte) (string, error) {
	var h struct {
		Key string `json:"key"`
	}
	if len(headerJSON) > 0 {
		if err := json.Unmarshal(headerJSON, &h); err != nil {
			return "", fmt.Errorf("harness kind: decode call header: %w", err)
		}
	}
	role, word, ok := strings.Cut(h.Key, ":")
	if !ok || role != "kind" {
		return "", fmt.Errorf("harness kind: the call's key %q is not a kind key (<role>:<word>)", h.Key)
	}
	switch word {
	case "skill", "hook", "marketplace", "doc":
		return word, nil
	}
	return "", fmt.Errorf("harness kind: the call names no word this plugin serves (header key %q)", h.Key)
}

// CLIMain is this plugin's command mode: a KIND serves rows over the method-table service and has
// no command of its own, so it refuses loudly rather than reporting success for work it never
// did.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-harness-kind: no command mode (asked with %v); a kind serves the `resolve` and `validate` rows\n", args)
	return 2
}
