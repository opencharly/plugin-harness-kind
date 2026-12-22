package harnesskind

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

func header(key string) []byte {
	return fmt.Appendf(nil, `{"call_id":%q,"key":%q,"project":"sha256:%s","deadline":"60s"}`, strings.Repeat("0", 32), key, strings.Repeat("a", 64))
}

// validate asks the plugin for one node, as core does, and answers its messages, or its error as one.
func validate(t *testing.T, plugin pb.CharlyClient, kind string, node spec.ValidateInput) []string {
	t.Helper()
	node.Reference = map[string]spec.Ref{}
	if node.Node == nil {
		node.Node = map[string]spec.KindNode{}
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
		return []string{failure(t, err, node.Identity)}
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

// failure is the text of the error a call for the node ended with: an `invalid` that names the node (D-PROTO-7).
func failure(t *testing.T, err error, identity spec.Ref) string {
	t.Helper()
	var failed *callerror.Error
	if status.Code(err) != codes.InvalidArgument || !errors.As(callerror.Received(err, nil), &failed) ||
		failed.Said.Code != "invalid" || failed.Said.Identity != identity {
		t.Errorf("the call for %s ended with %v, want an invalid that names the node", identity, err)
	}
	return err.Error()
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

func TestResolveAnswersTheBodyAndItsDigest(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	resolve := func(key, body string) (spec.ResolveOutput, string) {
		out, err := plugin.Resolve(t.Context(), &pb.ResolveInput{
			Resolve: fmt.Appendf(nil, `{"identity":"n","body":%s,"reference":{}}`, body), HeaderJson: header(key)})
		var answer spec.ResolveOutput
		if err != nil {
			return answer, failure(t, err, "n")
		}
		if err := json.Unmarshal(out.GetResolve(), &answer); err != nil {
			t.Fatal(err)
		}
		return answer, ""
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

	_, err := plugin.Resolve(t.Context(), &pb.ResolveInput{HeaderJson: header("kind:hook"),
		Resolve: fmt.Appendf(nil, `{"identity":"n","body":%s,"reference":{},"added_later":1}`, hook)})
	if err != nil {
		t.Errorf("a request with a field of a later contract was refused: %v", err)
	}

	for name, call := range map[string][2]string{
		"another kind's body": {"kind:skill", hook},
		"another kind":        {"kind:pod", hook},
		"another role":        {"verb:hook", hook},
		"no role":             {"hook", hook},
	} {
		if value, failed := resolve(call[0], call[1]); failed == "" {
			t.Errorf("%s: answered %+v, error %q", name, value, failed)
		}
	}
}

func TestAMarketplaceGivesEachFamilyItsBundle(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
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
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	r := repo(t.TempDir())
	r.skill(t, "good/SKILL.md", "good")
	r.write(t, "good/references/more.md", "More.\n")
	r.skill(t, "helper.md", "helper")
	r.write(t, "nameless/SKILL.md", "Text.\n")
	r.skill(t, "Bad_Name/SKILL.md", "Bad_Name")
	r.skill(t, "moved/SKILL.md", "other")
	r.skill(t, "moved.md", "other")
	r.skill(t, "SKILL.md", "rootless")
	r.skill(t, "good/guide.md", "guide")
	r.skill(t, "extra/SKILL.md", "extra")
	r.write(t, "extra/references/notes.txt", "Notes.\n")

	composed := map[string][]spec.Ref{"box": {"ns.app"}}
	// `owner:` names a candy of the node's own project, so neither of these composes it.
	foreign := map[string][]spec.Ref{"box": {"app", "other.app"}}
	const skill, agent = "skill of the candy app", "agent definition of the candy app"
	for _, c := range []struct {
		location string
		agent    bool
		always   []string // what is wrong whether or not a stack composes the owner
		composed []string // what is wrong only when one does
	}{
		{location: "good/SKILL.md"},
		{location: "helper.md", agent: true},
		{location: "missing/SKILL.md", composed: []string{skill, "no file", "missing/SKILL.md"}},
		{location: "missing.md", agent: true, composed: []string{agent, "no file", "missing.md"}},
		{location: "extra/SKILL.md", composed: []string{skill, "notes.txt"}},
		{location: "nameless/SKILL.md", always: []string{skill, "names no moniker"}},
		{location: "Bad_Name/SKILL.md", always: []string{skill, `"Bad_Name"`, "no #Name"}},
		{location: "moved/SKILL.md", always: []string{skill, `"other"`, `"moved"`}},
		{location: "moved.md", agent: true, always: []string{agent, `"other"`, `"moved"`}},
		{location: "SKILL.md", always: []string{skill, "<moniker>/SKILL.md"}},
		{location: "good/guide.md", always: []string{skill, "<moniker>/SKILL.md"}},
		{location: "good/SKILL.txt", agent: true, always: []string{agent, "<moniker>.md"}},
	} {
		for name, stack := range map[string]map[string][]spec.Ref{"composed": composed, "foreign": foreign} {
			t.Run(c.location+" "+name, func(t *testing.T) {
				want := c.always
				if want == nil && name == "composed" {
					want = c.composed
				}
				got := validate(t, plugin, "skill", spec.ValidateInput{Identity: "ns.guide", Repo_root: spec.Directory(r), Stack: stack,
					Body: body(c.location, "core", "app", c.agent)})
				if want == nil {
					expect(t, got)
				} else {
					expect(t, got, append(want, "D-VAL-27"))
				}
			})
		}
	}
	expect(t, validate(t, plugin, "skill", spec.ValidateInput{Identity: "guide", Repo_root: spec.Directory(r),
		Body: body("moved/SKILL.md", "core", "", false)}), []string{"the skill:", `"moved"`, "D-VAL-27"})
}

func TestSkillsDoNotShareAMoniker(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	here := repo(t.TempDir())
	here.skill(t, "same/SKILL.md", "same")
	here.skill(t, "same.md", "same")

	ask := func(agent bool, other spec.KindNode, stack map[string][]spec.Ref) []string {
		location := "same/SKILL.md"
		if agent {
			location = "same.md"
		}
		other.Identity, other.Reference = "second", map[string]spec.Ref{}
		if other.Kind == "" {
			other.Kind = "skill"
		}
		return validate(t, plugin, "skill", spec.ValidateInput{Identity: "first", Repo_root: spec.Directory(here), Stack: stack,
			Body: body(location, "core", "app", agent), Node: map[string]spec.KindNode{"ns.second": other}})
	}
	at := func(location, family, owner string, agent bool) spec.KindNode {
		return spec.KindNode{Body: body(location, family, owner, agent)}
	}
	both := map[string][]spec.Ref{"box": {"app", "ns.lib"}}
	apart := map[string][]spec.Ref{"box": {"app"}, "pod": {"ns.lib"}}

	// The other node's file is nowhere: its location is all the rule needs.
	expect(t, ask(false, at("b/same/SKILL.md", "tool", "lib", false), both), []string{"candy app", `"same"`, "ns.second", "candy lib", "box", "D-VAL-27"})
	expect(t, ask(false, at("b/same/SKILL.md", "tool", "lib", false), apart))
	expect(t, ask(false, at("b/same/SKILL.md", "core", "lib", false), apart), []string{`"same"`, "ns.second", "family core", "D-VAL-29"})
	expect(t, ask(false, at("b/same/SKILL.md", "core", "", false), nil), []string{"ns.second", "D-VAL-29"})
	expect(t, ask(false, at("b/same/SKILL.md", "core", "lib", false), both), []string{"D-VAL-27"}, []string{"D-VAL-29"})
	expect(t, ask(false, at("b/other/SKILL.md", "core", "lib", false), both))
	expect(t, ask(true, at("b/same.md", "core", "lib", true), both), []string{"agent definition", "D-VAL-27"}, []string{"agent definition", "D-VAL-29"})
	expect(t, ask(false, at("b/same.md", "core", "lib", true), both)) // an agent definition is no skill

	// A node of another kind is no skill, whatever its body says, and a field of a later release is no error.
	source := at("b/same/SKILL.md", "core", "lib", false)
	source.Kind = "source"
	expect(t, ask(false, source, both))
	later := at("b/same/SKILL.md", "core", "lib", false)
	later.Body["added_later"] = 1
	expect(t, ask(false, later, nil), []string{"D-VAL-29"})

	// A value the rule needs and cannot read is an error naming both nodes.
	for field, value := range map[string]any{"location": "/srv/SKILL.md", "family": "No Name", "owner": "No Name"} {
		odd := at("b/same/SKILL.md", "core", "lib", false)
		odd.Body[field] = value
		expect(t, ask(false, odd, both), []string{"ns.second", "first", field})
	}
}

func TestCallsRunAtOnce(t *testing.T) {
	server := NewServer()
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			_, err := server.Resolve(t.Context(), &pb.ResolveInput{HeaderJson: header("kind:doc"),
				Resolve: []byte(`{"identity":"n","body":{"description":"d"},"reference":{}}`)})
			if err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
}
