package harnesskind

// doc_input_test.go — the served #DocInput schema, through the SDK's own validator
// (sdk.NewSchemaValidator over the embedded schemaFS), so the test exercises the load gate
// itself: it accepts the authored doc node and refuses keys #DocInput does not declare and
// out-of-contract values.

import (
	"testing"

	"github.com/opencharly/sdk"
)

func TestDocInput(t *testing.T) {
	v, err := sdk.NewSchemaValidator(schemaFS, "schema")
	if err != nil {
		t.Fatalf("compile the served schema: %v", err)
	}
	for _, tc := range []struct {
		name, body string
		ok         bool
	}{
		{"minimal: landing omitted, README.md by default", `{"description":"d"}`, true},
		{"an empty landing", `{"description":"d","landing":""}`, false},
		{"full", `{"description":"d","release_repo":["opencharly/plugin-gh"],"extra_repo":["example.org/team/repo"],"projection":["cli","registry"],"hand_authored":["dock"],"landing":"README.md"}`, true},
		{"no description", `{"projection":["cli"]}`, false},
		{"a sources block", `{"description":"d","sources":{"release_repos":["plugin-gh"]}}`, false},
		{"a projections block", `{"description":"d","projections":{"cli":true}}`, false},
		{"a gates block", `{"description":"d","gates":{"prune":true}}`, false},
		{"a projection word outside the table", `{"description":"d","projection":["providers"]}`, false},
		{"a bare repository name", `{"description":"d","release_repo":["plugin-gh"]}`, false},
		{"a github.com-prefixed repository", `{"description":"d","release_repo":["github.com/opencharly/plugin-gh"]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := v.ValidateJSON("#DocInput", []byte(tc.body))
			if tc.ok && err != nil {
				t.Fatalf("#DocInput refused a valid body:\n%v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("#DocInput accepted an invalid body")
			}
		})
	}
}
