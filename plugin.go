// Package harnesskind serves the kind `marketplace`. `resolve` answers a node's body as its resolved value,
// and `validate` checks D-VAL-28, which a schema cannot express.
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own (D-CORE-4, D-PROTO-3).
package harnesskind

import (
	"embed"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

//go:embed schema cue.mod
var schema embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewKindServer("github.com/opencharly/plugin-harness-kind", schema, "schema", map[string]sdk.KindRules{"marketplace": bundleRule})
}
