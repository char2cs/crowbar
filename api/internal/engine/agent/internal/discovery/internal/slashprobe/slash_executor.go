package slashprobe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
)

type SlashExecutor interface {
	Command(
		d *descriptor.Descriptor,
		cwd string,
		opts probecmd.ModelProbeOptions,
		maxStdout int,
	) probecmd.ModelRunner
}
