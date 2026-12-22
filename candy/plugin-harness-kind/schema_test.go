package harnesskind

import (
	"bytes"
	"os"
	"regexp"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestTheSchemaTakesABodyOfEachKindAndNothingElse(t *testing.T) {
	ctx := cuecontext.New()
	module, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	const corpus = `"description":"d","caption":"C","imprint":"c","keeper":"k","codebase":"o/m","license":"MIT"`
	for definition, cases := range map[string]map[string]bool{
		"#Skill": {
			`{"description":"d","location":"s/SKILL.md","family":"core","owner":"charly","trigger":["deploy"]}`: true,
			`{"description":"d","location":"a.md","family":"core","agent":{}}`:                                  true,
			`{"description":"d","family":"core"}`:                                                               false,
			`{"description":"d","location":"../SKILL.md","family":"core"}`:                                      false,
			`{"description":"d","location":"s/SKILL.md","family":"core","category":"no-such"}`:                  false,
			`{"description":"d","location":"s/SKILL.md","family":"core","name":"s"}`:                            false,
			`{"description":"d","location":"s/SKILL.md","family":"core","content":"text"}`:                      false,
		},
		"#Hook": {
			`{"description":"d","location":"g.sh","event":"pre_tool_use","matcher":"Bash","when":{"contains":"git push"},"mode":"0755"}`: true,
			`{"description":"d","location":"g.sh","event":"stop","wire":false}`:                                                          true,
			`{"description":"d","event":"stop"}`:                                   false,
			`{"description":"d","location":"g.sh","event":"PreToolUse"}`:           false,
			`{"description":"d","location":"g.sh","event":"stop","language":"sh"}`: false,
		},
		"#Marketplace": {
			`{` + corpus + `,"family":{"core":{"bundle":"c-core","profile":["user"],"mcp_server":{"charly":{"command":"charly","arg":["mcp"]}},"server":{"a":{"argv":["b"]},"c":{"url":"https://example.com"}}}},"settings":{"enabled_family":["core"]}}`: true,
			`{` + corpus + `,"family":{"core":{}}}`:                                                          false,
			`{` + corpus + `,"family":{"core":{"bundle":"c-core","profile":["user","user"]}}}`:               false,
			`{` + corpus + `,"family":{"core":{"bundle":"c-core","server":{"a":{"argv":["b"],"url":"u"}}}}}`: false,
			`{` + corpus + `}`: false,
			`{"description":"d","family":{"core":{"bundle":"c-core"}}}`: false,
		},
		"#Doc": {
			`{"description":"d"}`: true,
			`{"description":"d","projection":["registry","recipe"],"release_repo":["o/m"]}`: true,
			`{"projection":["cli"]}`:                           false,
			`{"description":"d","projection":["cli","cli"]}`:   false,
			`{"description":"d","projection":["no-such"]}`:     false,
			`{"description":"d","release_repo":["o/m","o/m"]}`: false,
		},
	} {
		def := module.LookupPath(cue.ParsePath(definition))
		if err := def.Err(); err != nil {
			t.Fatal(err)
		}
		for body, valid := range cases {
			err := def.Unify(ctx.CompileString(body)).Validate(cue.Concrete(true))
			if (err == nil) != valid {
				t.Errorf("%s %s: %v, want valid=%v", definition, body, err, valid)
			}
		}
	}
}

// The module file has to name a version of spec, and nothing reads it (D-SCH-8), so it could only
// mislead if it differed from the one go.mod links.
func TestTheSchemaModuleNamesTheLinkedSpec(t *testing.T) {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	cuemod, err := os.ReadFile("cue.mod/module.cue")
	if err != nil {
		t.Fatal(err)
	}
	linked := regexp.MustCompile(`github\.com/opencharly/spec (v\S+)`).FindSubmatch(gomod)
	named := regexp.MustCompile(`"github\.com/opencharly/spec@v0": v: "(v[^"]+)"`).FindSubmatch(cuemod)
	if linked == nil || named == nil || !bytes.Equal(linked[1], named[1]) {
		t.Errorf("go.mod links spec %q and cue.mod/module.cue names %q", linked, named)
	}
}
