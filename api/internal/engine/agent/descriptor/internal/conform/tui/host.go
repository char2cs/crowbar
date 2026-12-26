package tui

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
)

type Host interface {
	Options() live.Options
	Descriptor() *spec.Descriptor
	Runtime() providerport.Runtime
	HookRecords() []live.HookRecord
	HasHook(event string) bool
	TmpDir(name string) (string, error)
	Spawn(ctx context.Context, tmp string, steps []inject.Step) (*process.Term, error)
}
