package harnesskind

// schema_compose_test.go — the control the imported schema needs: it composes through the
// module-aware compose the host and the params generator use, and each word's Input def
// enforces the contract's shape — the DESIGN §15 typed-kinds bodies validate, the legacy
// self-contained fields are refused.

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestServedSchemaImportsTheContract(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, schemaFS, "schema")
	if err != nil {
		t.Fatalf("compose the served schema: %v", err)
	}
	accept := map[string]string{
		"#SkillInput":       `{description: "d", family: "core", trigger: ["deploy add"], owner: "charly"}`,
		"#HookInput":        `{description: "d", event: "pre_tool_use", matcher: "Bash", when: {contains: "git push"}, mode: "0755"}`,
		"#MarketplaceInput": `{description: "d", family: {core: {description: "Bring boxes to life.", keyword: ["deploy"], mcp_server: {charly: {command: "charly", arg: ["mcp", "serve"]}}}}}`,
		"#DocInput":         `{description: "d", projection: ["registry", "recipe"]}`,
	}
	refuse := map[string]string{
		"#SkillInput":       `{family: "core", owner: "charly", name: "deploy-skill", content: "inline"}`,
		"#HookInput":        `{name: "gate.sh", content: "echo hi", trigger: "PreToolUse"}`,
		"#MarketplaceInput": `{name: "charly-plugins", families: {core: {category: "commands"}}}`,
		"#DocInput":         `{projection: ["cli"]}`,
	}
	for _, def := range []string{"#SkillInput", "#HookInput", "#MarketplaceInput", "#DocInput"} {
		d := schema.LookupPath(cue.ParsePath(def))
		if err := d.Err(); err != nil {
			t.Fatalf("%s is not defined in the composed schema: %v", def, err)
		}
		if err := d.Unify(ctx.CompileString(accept[def])).Validate(cue.Concrete(true)); err != nil {
			t.Errorf("%s refused a DESIGN-shaped body (%s): %v", def, accept[def], err)
		}
		if err := d.Unify(ctx.CompileString(refuse[def])).Validate(cue.Concrete(true)); err == nil {
			t.Errorf("%s accepted a body outside the contract (%s)", def, refuse[def])
		}
	}
}
