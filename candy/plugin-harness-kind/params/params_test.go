package params

import (
	"bytes"
	"flag"
	"os"
	"testing"

	"github.com/opencharly/spec/schemaparams"
)

var update = flag.Bool("update", false, "write cue_types_gen.go from the schema")

// It stands beside the types and not beside the plugin's code, so it runs while that code does not
// compile with a changed type.
func TestTheGoTypesAreGeneratedFromTheSchema(t *testing.T) {
	const file = "cue_types_gen.go"
	generated, err := schemaparams.Generate("../schema", "params")
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile(file, generated, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	committed, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generated, committed) {
		t.Errorf("%s is not what the schema generates; run: go test ./params -update", file)
	}
}
