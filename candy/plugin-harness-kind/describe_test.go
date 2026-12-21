package harnesskind

import (
	"context"
	"testing"

	pb "github.com/opencharly/spec/proto"
)

// TestDescribeNamesModuleAndMethods — the plugin names its module and the methods of its keys, and
// nothing else (D-PROTO-5).
func TestDescribeNamesModuleAndMethods(t *testing.T) {
	out, err := NewServer().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	const want = `{"module":"github.com/opencharly/plugin-harness-kind/candy/plugin-harness-kind","method":{"kind":{"doc":["resolve","validate"],"hook":["resolve","validate"],"marketplace":["resolve","validate"],"skill":["resolve","validate"]}}}`
	if got := string(out.GetDescribe()); got != want {
		t.Fatalf("describe answered %s, want %s", got, want)
	}
}
