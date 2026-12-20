package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
)

type Deps struct {
	Plan        func(ctx context.Context, threadID string, d *mapping.AliasDescriptor) (modeldelivery.SessionLaunch, error)
	Require     func(ctx context.Context, threadID string, live model.Runner, d *mapping.AliasDescriptor) error
	FreshSteps  func(d *mapping.AliasDescriptor) ([]spawn.Step, bool)
	ResumeSteps func(d *mapping.AliasDescriptor) ([]spawn.Step, bool)
	ResumeArg   func(d *mapping.AliasDescriptor) (string, bool)
	Handoff     *Handoff
}
