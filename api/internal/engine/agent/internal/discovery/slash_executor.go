package discovery

import "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"

type SlashExecutor interface {
	Command(
		d *descriptor.Descriptor,
		cwd string,
		opts ModelProbeOptions,
		maxStdout int,
	) ModelRunner
}
