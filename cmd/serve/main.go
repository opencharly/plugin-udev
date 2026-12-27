// Command serve runs the plugin as a process of its own, on the descriptors core hands it (D-PROTO-2).
package main

import (
	udev "github.com/opencharly/plugin-udev"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(udev.NewServer()) }
