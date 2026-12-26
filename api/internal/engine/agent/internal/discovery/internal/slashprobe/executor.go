package slashprobe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

type Executor interface {
	Command(
		d *descriptor.Descriptor,
		cwd string,
		opts spawn.ProbeOptions,
		maxStdout int,
	) process.Probe
}
