package harnesskind

import (
	"reflect"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestAMarketplaceResolvesToItsBody(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	node := corpus(map[string]string{"core": "c-core"})
	seen, failed := plugintest.Resolve(t.Context(), t, plugin, "marketplace", spec.NodeInput{Identity: "n", Body: node})
	if failed != "" || !reflect.DeepEqual(seen.Value, node) {
		t.Errorf("resolved to %+v, error %q, want the body %+v", seen.Value, failed, node)
	}
}

func TestAMarketplaceGivesEachFamilyItsBundle(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	for _, c := range []struct {
		bundle map[string]string
		words  []string // each stands in the one message; none means no message
	}{
		{bundle: map[string]string{"core": "c-core", "build": "c-build"}},
		{bundle: map[string]string{"core": "c-core", "build": "c-core", "tools": "c-tools"}, words: []string{"build, core", `"c-core"`, "D-VAL-28"}},
	} {
		got, failed := plugintest.Validate(t.Context(), t, plugin, "marketplace", spec.ValidateInput{Identity: "corpus", Body: corpus(c.bundle)})
		if failed != "" || len(got) != min(len(c.words), 1) {
			t.Fatalf("%v: %+v, error %q", c.bundle, got, failed)
		}
		for _, word := range c.words {
			if !strings.Contains(got[0].Message, word) {
				t.Errorf("message %q does not name %q", got[0].Message, word)
			}
		}
	}
}

// corpus is the body of a marketplace whose families install as these bundles.
func corpus(bundle map[string]string) spec.Opaque {
	family := map[string]any{}
	for name, b := range bundle {
		family[name] = map[string]any{"bundle": b}
	}
	return spec.Opaque{"description": "d", "caption": "C", "imprint": "c", "keeper": "k", "codebase": "o/m", "license": "MIT", "family": family}
}
