package harnesskind

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAMarketplaceAndNothingElse(t *testing.T) {
	const corpus = `"description":"d","caption":"C","imprint":"c","keeper":"k","codebase":"o/m","license":"MIT"`
	plugintest.Schema(t, map[string]map[string]bool{
		"#Marketplace": {
			`{` + corpus + `,"family":{"core":{"bundle":"c-core","profile":["user"],"mcp_server":{"charly":{"command":"charly","arg":["mcp"]}},"server":{"a":{"argv":["b"]},"c":{"url":"https://example.com"}}}},"settings":{"enabled_family":["core"]}}`: true,
			`{` + corpus + `,"family":{"core":{}}}`:                                                          false,
			`{` + corpus + `,"family":{"core":{"bundle":"c-core","profile":["user","user"]}}}`:               false,
			`{` + corpus + `,"family":{"core":{"bundle":"c-core","server":{"a":{"argv":["b"],"url":"u"}}}}}`: false,
			`{` + corpus + `}`: false,
			`{"description":"d","family":{"core":{"bundle":"c-core"}}}`: false,
		},
	})
}
