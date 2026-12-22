package dispatch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
)

func NewDescriptorPlans() interface {
	ResumeArg(d *mapping.AliasDescriptor) (string, bool)
	RestartRequired(d *mapping.AliasDescriptor, launched, desired selection.Selection) bool
} {
	return newDescriptorPlans()
}

func NewPromptAPI(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) interface {
	Push(ctx context.Context, runnerID string, values map[string]string) error
	Connected(runnerID string) bool
} {
	return promptAPI{conns: conns}
}

func NewPromptAttached(
	attached binding.Attached[*spawn.AliasDescriptor],
) interface {
	Attached(runnerID string) bool
} {
	return promptAttached{attached: attached}
}

func NewPromptDisplacer(
	ender process.Displacing,
) interface {
	MarkDisplaced(threadID string)
	QuitOutgoing(ctx context.Context, threadID string) error
} {
	return promptDisplacer{ender: ender}
}

func NewPromptEndings(
	ender process.Ending,
) interface {
	MarkEnding(runner model.Runner, cause string) (retiring bool)
	EndMarked(ctx context.Context, runner model.Runner) error
} {
	return promptEndings{ender: ender}
}
