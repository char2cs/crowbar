package modellist

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

type ModelExecutor interface {
	Executable(cmd string) string
	Command(
		d *descriptor.Descriptor,
		cwd string,
		opts spawn.ProbeOptions,
		maxStdout int,
	) process.Probe
	Call(
		ctx context.Context,
		d *descriptor.Descriptor,
		cwd string,
		opts spawn.ProbeOptions,
		method string,
		params map[string]any,
	) (
		[]byte,
		error,
	)
}
