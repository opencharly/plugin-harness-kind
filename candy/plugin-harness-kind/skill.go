package harnesskind

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opencharly/plugin-harness-kind/candy/plugin-harness-kind/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/candywalk"
	"github.com/opencharly/spec/spec"
)

// skill is one `skill` node of the load: a skill, or an agent definition when its body has `agent:`.
type skill struct {
	identity spec.Ref
	params.Skill
	agent bool
	root  spec.Directory
}

func newSkill(identity spec.Ref, body spec.Opaque, root spec.Directory) (skill, error) {
	s := skill{identity: identity, root: root}
	_, s.agent = body["agent"]
	return s, decode(body, &s.Skill)
}

// noun names what the node is in a message.
func (s skill) noun() string {
	if s.agent {
		return "agent definition"
	}
	return "skill"
}

// ownerRef is the owner candy as a stack names it: `owner:` is a name of the project that defines the
// node (D-REF-6), so it stands under the same namespace as the node.
func (s skill) ownerRef() spec.Ref {
	if s.Owner == "" {
		return ""
	}
	return s.identity[:strings.LastIndex(string(s.identity), ".")+1] + spec.Ref(s.Owner)
}

// moniker reads the node's file and answers the name a harness knows it by.
func (s skill) moniker() (string, error) {
	file, err := candywalk.ReadNodeBody(string(s.root), string(s.Location), s.agent)
	if err != nil {
		return "", err
	}
	if file == nil {
		return "", fmt.Errorf("there is no file at its location %s", s.Location)
	}
	if err := sdk.ValidateGenerated("#Name", file.Moniker); err != nil {
		return "", fmt.Errorf("the frontmatter of %s has the name %q, which is no #Name", s.Location, file.Moniker)
	}
	return file.Moniker, nil
}

// skillRules checks a node against its file and against the other skill nodes of the load: D-VAL-27
// where a stack composes its owner, and D-VAL-29 within its family. A shared moniker is reported at
// each of the nodes that have it.
func skillRules(node spec.ValidateInput) ([]string, error) {
	self, err := newSkill(node.Identity, node.Body, node.Repo_root)
	if err != nil {
		return nil, err
	}
	stacks := composing(node.Stack, self.ownerRef())
	name, err := self.moniker()
	if err != nil {
		if len(stacks) == 0 {
			return nil, nil // no stack installs the file, and without a moniker it shares none
		}
		return []string{fmt.Sprintf("the %s of the candy %s: %v (D-VAL-27)", self.noun(), self.Owner, err)}, nil
	}
	var broken []string
	for _, identity := range slices.Sorted(maps.Keys(node.Kind_node)) {
		n := node.Kind_node[identity]
		other, err := newSkill(spec.Ref(identity), n.Body, n.Repo_root)
		if err != nil {
			return nil, err
		}
		if other.agent != self.agent {
			continue
		}
		both := intersection(stacks, composing(node.Stack, other.ownerRef()))
		if len(both) == 0 && other.Family != self.Family {
			continue
		}
		if shared, err := other.moniker(); err != nil || shared != name {
			continue // the call for the other node reports what is wrong with its file
		}
		if len(both) > 0 {
			broken = append(broken, fmt.Sprintf("the %s %q of the candy %s has the name of %s of the candy %s, and %s composes both (D-VAL-27)",
				self.noun(), name, self.Owner, other.identity, other.Owner, strings.Join(both, ", ")))
		}
		if other.Family == self.Family {
			broken = append(broken, fmt.Sprintf("the %s %q has the name of %s, and both are in the family %s (D-VAL-29)", self.noun(), name, other.identity, self.Family))
		}
	}
	return broken, nil
}

// composing answers the stacks that compose a candy, sorted.
func composing(stack map[string][]spec.Ref, candy spec.Ref) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(stack)) {
		if candy != "" && slices.Contains(stack[name], candy) {
			names = append(names, name)
		}
	}
	return names
}

func intersection(a, b []string) []string {
	return slices.DeleteFunc(slices.Clone(a), func(name string) bool { return !slices.Contains(b, name) })
}
