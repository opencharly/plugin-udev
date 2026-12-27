package udev

import (
	"context"
	"testing"

	pb "github.com/opencharly/spec/proto"
)

// TestDescribeNamesTheUdevSubcommand proves the describe reply names the plugin's module and the
// one key it serves (D-PROTO-5).
func TestDescribeNamesTheUdevSubcommand(t *testing.T) {
	out, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(out.GetDescribe()), `{"module":"github.com/opencharly/plugin-udev","method":{"subcommand":{"udev":["run"]}}}`; got != want {
		t.Errorf("describe answered %s, want %s", got, want)
	}
}
