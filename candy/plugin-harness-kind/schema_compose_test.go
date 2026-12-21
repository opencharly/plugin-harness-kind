package harnesskind

// schema_compose_test.go — the control the imported schema needs: it composes through the
// module-aware compose the host and the params generator use, and each word's Input def
// enforces the contract's shape — the DESIGN §15 typed-kinds bodies validate, the legacy
// self-contained fields are refused.

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestServedSchemaImportsTheContract(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatalf("compose the served schema: %v", err)
	}
	accept := map[string]string{
		"#SkillInput":       `{description: "d", location: ".agents/skills/deploy/SKILL.md", family: "core", trigger: ["deploy add"], owner: "charly"}`,
		"#HookInput":        `{description: "d", location: ".agents/hooks/guard-push.sh", event: "pre_tool_use", matcher: "Bash", when: {contains: "git push"}, mode: "0755"}`,
		"#MarketplaceInput": `{description: "d", caption: "OpenCharly", imprint: "opencharly-marketplace", keeper: "aitrawog", codebase: "opencharly/marketplace", license: "MIT", family: {core: {bundle: "charly-core", description: "Bring boxes to life.", keyword: ["deploy"], mcp_server: {charly: {command: "charly", arg: ["mcp", "serve"]}}}}}`,
		"#DocInput":         `{description: "d", projection: ["registry", "recipe"]}`,
	}
	refuse := map[string]string{
		"#SkillInput":       `{family: "core", owner: "charly", name: "deploy-skill", content: "inline"}`,
		"#HookInput":        `{name: "gate.sh", content: "echo hi", trigger: "PreToolUse"}`,
		"#MarketplaceInput": `{name: "charly-plugins", families: {core: {category: "commands"}}}`,
		"#DocInput":         `{projection: ["cli"]}`,
	}
	// A body that lacks a field the contract requires is refused, and a hook names no language
	// (DESIGN §15, D-KIND-6): its definitions are the contract's own.
	refuseMore := map[string][]string{
		"#SkillInput": {`{description: "d", family: "core", owner: "charly"}`},
		"#HookInput": {
			`{description: "d", event: "pre_tool_use"}`,
			`{description: "d", location: ".agents/hooks/g.py", event: "pre_tool_use", language: "py"}`,
		},
		"#MarketplaceInput": {
			`{description: "d", family: {core: {bundle: "charly-core"}}}`,
			`{description: "d", caption: "C", imprint: "c-marketplace", keeper: "k", codebase: "o/m", license: "MIT", family: {core: {}}}`,
		},
	}
	for _, def := range []string{"#SkillInput", "#HookInput", "#MarketplaceInput", "#DocInput"} {
		d := schema.LookupPath(cue.ParsePath(def))
		if err := d.Err(); err != nil {
			t.Fatalf("%s is not defined in the composed schema: %v", def, err)
		}
		if err := d.Unify(ctx.CompileString(accept[def])).Validate(cue.Concrete(true)); err != nil {
			t.Errorf("%s refused a DESIGN-shaped body (%s): %v", def, accept[def], err)
		}
		for _, body := range append([]string{refuse[def]}, refuseMore[def]...) {
			if err := d.Unify(ctx.CompileString(body)).Validate(cue.Concrete(true)); err == nil {
				t.Errorf("%s accepted a body outside the contract (%s)", def, body)
			}
		}
	}
}
