package harnesskind

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opencharly/plugin-harness-kind/params"
	"github.com/opencharly/spec/spec"
)

// bundleRule is D-VAL-28: each family of a marketplace installs as its own bundle.
func bundleRule(_ context.Context, node spec.ValidateInput) ([]string, error) {
	raw, err := json.Marshal(node.Body)
	if err != nil {
		return nil, err
	}
	var m params.Marketplace
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	families := map[spec.Name][]string{}
	for _, family := range slices.Sorted(maps.Keys(m.Family)) {
		bundle := m.Family[family].Bundle
		families[bundle] = append(families[bundle], family)
	}
	var broken []string
	for _, bundle := range slices.Sorted(maps.Keys(families)) {
		if shared := families[bundle]; len(shared) > 1 {
			broken = append(broken, fmt.Sprintf("the families %s all install as the bundle %q (D-VAL-28)", strings.Join(shared, ", "), bundle))
		}
	}
	return broken, nil
}
