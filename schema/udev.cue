package schema

import "github.com/opencharly/spec/schema"

// Manage the udev rules that give rootless containers access to the host's GPU devices.
#UdevSubcommand: schema.#CommandTable & {
	// Print the udev rule content to standard output.
	generate: {deadline: "1m", argument: close({})}
	// Write the rules file and reload udev (requires sudo).
	install: {deadline: "1m", mutates: true, argument: close({})}
	// Remove the rules file and reload udev (requires sudo).
	remove: {deadline: "1m", mutates: true, argument: close({})}
	// Report the GPU devices, the user's groups and the rules file's state.
	status: {deadline: "1m", argument: close({})}
}
