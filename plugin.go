// Package udev is the charly plugin owning the `charly udev` command (D-PLUG-1): the udev rules that
// give rootless containers access to the host's GPU devices. It serves the `subcommand:udev` key's
// `run` row on the one method table (D-PROTO-1) and answers `describe` with sdk.Meta (D-PROTO-5).
package udev

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// Module is the plugin's Go module and the module its describe names (D-PROTO-5).
const Module = "github.com/opencharly/plugin-udev"

// NewMeta returns the describe half of this plugin's CharlyServer: its subcommand key (`subcommand:udev`,
// the `run` row) and the module's name.
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: Module}
	d.Method.Subcommand = map[string][]spec.Word{"udev": {"run"}}
	return sdk.NewMeta(d)
}

// server serves the rows of the `subcommand` role this plugin provides: sdk.Meta answers `describe`, and Run
// serves the `run` row.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor cmd/serve passes to transport.Serve.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Run answers the `run` row of `subcommand:udev` (D-CLI-8): core reads the command line by the
// plugin's #UdevSubcommand definition and hands the parsed arguments by name under #RunInput.config.
func (server) Run(stream pb.Charly_RunServer) error {
	return sdk.ServeCommandTable(stream, "udev", runUdev)
}
