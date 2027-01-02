package structure

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/naming"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/reading"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space"
)

func New(
	deps Deps,
) Flows {
	mover := relocation.New(deps.Folders, deps.Relocator, deps.Threads, deps.Spaces, deps.View, deps.Registry,
		deps.Action, deps.Moves, deps.Threads)
	return Flows{
		Read:   reading.New(deps.Folders, deps.Threads, deps.View, deps.Registry, deps.Intents),
		Create: creation.New(deps.Folders, deps.Registry),
		Rename: naming.New(deps.Folders, deps.Hook, deps.Registry, deps.Action, deps.Spaces),
		Move:   mover,
		Delete: removal.New(deps.Folders, deps.Threads, deps.Editor, deps.Starter, deps.Settler),
		Space: space.New(deps.Starter, deps.Settler, deps.Intents, deps.Folders, deps.Threads, deps.Editor, deps.Owners,
			deps.Records),
		Due:   obligation.New(deps.Bus, deps.Moves, deps.Relocator, deps.Action, deps.Folders, deps.Spaces, mover),
		Retry: retrial.New(deps.Hook, deps.Action, deps.Spaces),
	}
}
