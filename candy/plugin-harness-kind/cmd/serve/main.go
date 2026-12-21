// Command serve is the plugin as a process of its own: it serves the plugin's rows of the Charly
// service on the descriptor core inherits to it (D-PROTO-2).
package main

import (
	harnesskind "github.com/opencharly/plugin-harness-kind/candy/plugin-harness-kind"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(harnesskind.NewServer(), harnesskind.CLIMain) }
