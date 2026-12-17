// Command serve is the OUT-OF-PROCESS entrypoint for the skill/hook/marketplace/doc harness-kind
// plugin: a thin shim serving the importable CharlyServer over gRPC (the SAME server compiles
// INTO charly in-process via plugins_generated.go, its default compiled-in placement).
package main

import (
	harnesskind "github.com/opencharly/plugin-harness-kind/candy/plugin-harness-kind"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(harnesskind.NewServer(), harnesskind.CLIMain) }
