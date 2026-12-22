package harnesskind

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

func header(key string) []byte {
	return fmt.Appendf(nil, `{"call_id":%q,"key":%q,"project":"sha256:%s","deadline":"60s"}`, strings.Repeat("0", 32), key, strings.Repeat("a", 64))
}

// validate asks the plugin for one node, as core does, and answers its messages, or its error as one.
func validate(t *testing.T, plugin pb.CharlyClient, kind string, node spec.ValidateInput) []string {
	t.Helper()
	node.Reference = map[string]spec.Resolved{}
	if node.Kind_node == nil {
		node.Kind_node = map[string]spec.KindNode{}
	}
	if node.Stack == nil {
		node.Stack = map[string][]spec.Ref{}
	}
	raw, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	out, err := plugin.Validate(t.Context(), &pb.ValidateInput{Validate: raw, HeaderJson: header("kind:" + kind)})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.GetErrorJson()) > 0 {
		return []string{string(out.GetErrorJson())}
	}
	var answer spec.ValidateOutput
	if err := json.Unmarshal(out.GetValidate(), &answer); err != nil {
		t.Fatal(err)
	}
	var messages []string
	for _, d := range answer.Diagnostic {
		if d.Severity != spec.SeverityError || d.Path != string(node.Identity) {
			t.Errorf("the diagnostic %+v is no error of the node %s", d, node.Identity)
		}
		messages = append(messages, d.Message)
	}
	return messages
}

// expect holds the messages to one per entry of want, each with every word of its entry.
func expect(t *testing.T, got []string, want ...[]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d messages %q, want %d", len(got), got, len(want))
	}
	for i, words := range want {
		for _, word := range words {
			if !strings.Contains(got[i], word) {
				t.Errorf("message %q does not name %q", got[i], word)
			}
		}
	}
}

func TestThePluginNamesItsModuleAndMethods(t *testing.T) {
	d, err := plugintest.Start(t, "./cmd/serve", &pb.UnimplementedCharlyServer{}).Describe(t.Context(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"module":"` + module + `","method":{"kind":{"doc":["resolve","validate"],"hook":["resolve","validate"],"marketplace":["resolve","validate"],"skill":["resolve","validate"]}}}`
	if got := string(d.GetDescribe()); got != want {
		t.Errorf("describe answered %s, want %s", got, want)
	}
}

func TestResolveAnswersTheBodyAndItsDigest(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", &pb.UnimplementedCharlyServer{})
	resolve := func(key, body string) (spec.ResolveOutput, string) {
		out, err := plugin.Resolve(t.Context(), &pb.ResolveInput{
			Resolve: fmt.Appendf(nil, `{"identity":"n","body":%s,"reference":{}}`, body), HeaderJson: header(key)})
		if err != nil {
			t.Fatal(err)
		}
		var answer spec.ResolveOutput
		if len(out.GetErrorJson()) == 0 {
			if err := json.Unmarshal(out.GetResolve(), &answer); err != nil {
				t.Fatal(err)
			}
		}
		return answer, string(out.GetErrorJson())
	}

	const hook = `{"description":"d","event":"stop","location":"g.sh","wire":false}`
	first, failed := resolve("kind:hook", hook)
	if failed != "" {
		t.Fatal(failed)
	}
	if value, err := json.Marshal(first.Value); err != nil || string(value) != hook {
		t.Errorf("the value is %s (%v), want the body %s", value, err, hook)
	}
	if again, _ := resolve("kind:hook", hook); first.Digest == "" || again.Digest != first.Digest {
		t.Errorf("one body has the digests %q and %q", first.Digest, again.Digest)
	}
	if other, _ := resolve("kind:hook", strings.Replace(hook, "g.sh", "h.sh", 1)); other.Digest == first.Digest {
		t.Errorf("two bodies share the digest %q", first.Digest)
	}

	later, err := plugin.Resolve(t.Context(), &pb.ResolveInput{HeaderJson: header("kind:hook"),
		Resolve: fmt.Appendf(nil, `{"identity":"n","body":%s,"reference":{},"added_later":1}`, hook)})
	if err != nil || len(later.GetErrorJson()) > 0 {
		t.Errorf("a request with a field of a later contract was refused: %v %s", err, later.GetErrorJson())
	}

	for name, call := range map[string][2]string{
		"another kind's body": {"kind:skill", hook},
		"another kind":        {"kind:pod", hook},
		"another role":        {"verb:hook", hook},
	} {
		if value, failed := resolve(call[0], call[1]); !strings.Contains(failed, `"invalid"`) {
			t.Errorf("%s: answered %+v, error %q", name, value, failed)
		}
	}
}

func TestAMarketplaceGivesEachFamilyItsBundle(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", &pb.UnimplementedCharlyServer{})
	corpus := func(bundle map[string]string) spec.ValidateInput {
		family := map[string]any{}
		for name, b := range bundle {
			family[name] = map[string]any{"bundle": b}
		}
		return spec.ValidateInput{Identity: "corpus", Repo_root: "/repo", Body: spec.Opaque{"description": "d", "caption": "C",
			"imprint": "c", "keeper": "k", "codebase": "o/m", "license": "MIT", "family": family}}
	}
	expect(t, validate(t, plugin, "marketplace", corpus(map[string]string{"core": "c-core", "build": "c-build"})))
	expect(t, validate(t, plugin, "marketplace", corpus(map[string]string{"core": "c-core", "build": "c-core", "tools": "c-tools"})),
		[]string{"build, core", `"c-core"`, "D-VAL-28"})
}

// repo is a repository with skill files.
type repo string

func (r repo) write(t *testing.T, path, text string) {
	t.Helper()
	path = filepath.Join(string(r), path)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (r repo) skill(t *testing.T, path, moniker string) {
	t.Helper()
	r.write(t, path, "---\nname: "+moniker+"\ndescription: d\n---\n\nText.\n")
}

func body(location, family, owner string, agent bool) spec.Opaque {
	b := spec.Opaque{"description": "d", "location": location, "family": family}
	if owner != "" {
		b["owner"] = owner
	}
	if agent {
		b["agent"] = map[string]any{}
	}
	return b
}

func TestASkillHasItsFile(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", &pb.UnimplementedCharlyServer{})
	r := repo(t.TempDir())
	r.skill(t, "good/SKILL.md", "good")
	r.write(t, "good/references/more.md", "More.\n")
	r.write(t, "nameless/SKILL.md", "Text.\n")
	r.skill(t, "badname/SKILL.md", "Bad_Name")
	r.skill(t, "extra/SKILL.md", "extra")
	r.write(t, "extra/references/notes.txt", "Notes.\n")

	composed := map[string][]spec.Ref{"box": {"ns.app"}}
	ask := func(location string, agent bool, stack map[string][]spec.Ref) []string {
		return validate(t, plugin, "skill", spec.ValidateInput{Identity: "ns.guide", Repo_root: spec.Directory(r), Stack: stack,
			Body: body(location, "core", "app", agent)})
	}
	expect(t, ask("good/SKILL.md", false, composed))
	expect(t, ask("missing/SKILL.md", false, composed), []string{"skill of the candy app", "missing/SKILL.md", "D-VAL-27"})
	expect(t, ask("missing.md", true, composed), []string{"agent definition of the candy app", "missing.md", "D-VAL-27"})
	expect(t, ask("nameless/SKILL.md", false, composed), []string{"candy app", "D-VAL-27"})
	expect(t, ask("badname/SKILL.md", false, composed), []string{`"Bad_Name"`, "D-VAL-27"})
	expect(t, ask("extra/SKILL.md", false, composed), []string{"notes.txt", "D-VAL-27"})

	// The rule holds for a skill whose owner a stack composes, and `owner:` names a candy of the node's own project.
	expect(t, ask("missing/SKILL.md", false, map[string][]spec.Ref{"box": {"app", "other.app"}}))
}

func TestSkillsDoNotShareAName(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", &pb.UnimplementedCharlyServer{})
	here, there := repo(t.TempDir()), repo(t.TempDir())
	here.skill(t, "a/SKILL.md", "same")
	there.skill(t, "b/SKILL.md", "same")
	there.skill(t, "c/SKILL.md", "other")

	ask := func(other spec.Opaque, stack map[string][]spec.Ref) []string {
		return validate(t, plugin, "skill", spec.ValidateInput{Identity: "first", Repo_root: spec.Directory(here), Stack: stack,
			Body:      body("a/SKILL.md", "core", "app", false),
			Kind_node: map[string]spec.KindNode{"ns.second": {Body: other, Repo_root: spec.Directory(there)}}})
	}
	both := map[string][]spec.Ref{"box": {"app", "ns.lib"}}
	apart := map[string][]spec.Ref{"box": {"app"}, "pod": {"ns.lib"}}

	expect(t, ask(body("b/SKILL.md", "tool", "lib", false), both), []string{`"same"`, "app", "ns.second", "lib", "box", "D-VAL-27"})
	expect(t, ask(body("b/SKILL.md", "tool", "lib", false), apart))
	expect(t, ask(body("b/SKILL.md", "core", "lib", false), apart), []string{`"same"`, "ns.second", "family core", "D-VAL-29"})
	expect(t, ask(body("b/SKILL.md", "core", "", false), nil), []string{"ns.second", "D-VAL-29"})
	expect(t, ask(body("b/SKILL.md", "core", "lib", false), both), []string{"D-VAL-27"}, []string{"D-VAL-29"})
	expect(t, ask(body("c/SKILL.md", "core", "lib", false), both))
	expect(t, ask(body("b/SKILL.md", "core", "lib", true), both)) // an agent definition is no skill
	expect(t, ask(body("gone/SKILL.md", "core", "lib", false), both))
}

func TestCallsRunAtOnce(t *testing.T) {
	server := NewServer()
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			out, err := server.Resolve(t.Context(), &pb.ResolveInput{HeaderJson: header("kind:doc"),
				Resolve: []byte(`{"identity":"n","body":{"description":"d"},"reference":{}}`)})
			if err != nil || len(out.GetErrorJson()) > 0 {
				t.Errorf("%v %s", err, out.GetErrorJson())
			}
		})
	}
	group.Wait()
}
