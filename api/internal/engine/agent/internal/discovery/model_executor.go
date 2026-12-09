package discovery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type ModelExecutor interface {
	Executable(cmd string) string
	Command(
		d *descriptor.Descriptor,
		cwd string,
		opts ModelProbeOptions,
		maxStdout int,
	) ModelRunner
	Call(
		ctx context.Context,
		d *descriptor.Descriptor,
		cwd string,
		opts ModelProbeOptions,
		method string,
		params map[string]any,
	) (
		[]byte,
		error,
	)
}
