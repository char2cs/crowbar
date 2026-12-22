package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/naming"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation"
	obligationport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/reading"
	relocationport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/port"
	removalport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/operation"
	spaceport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/port"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type Deps struct {
	Folders interface {
		reading.Folders
		creation.Folders
		naming.Folders
		relocationport.MoveFolders
		relocationport.MovePlaces
		removalport.DeleteFolders
		spaceport.SpaceFolders
		obligationport.DueFolders
	}
	Threads interface {
		reading.Threads
		removalport.DeleteThreads
		spaceport.SpaceThreads
		threadview.Working
		Get(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
	Editor interface {
		Stop(
			ctx context.Context,
			id string,
		) error
		Delete(
			ctx context.Context,
			id string,
		) (
			[]string,
			error,
		)
	}
	Relocator interface {
		relocationport.MoveThreads
		obligationport.DueThreads
	}
	Moves obligation.Moves
	View  interface {
		reading.Extensions
		relocationport.MoveExtensions
	}
	Registry creation.Extensions
	Hook     interface {
		naming.Extensions
		retrial.Extensions
	}
	Action interface {
		obligationport.DueExtensions
		Action(
			ctx context.Context,
			id extension.ID,
			action string,
			origin event.Origin,
			call shape.CallContext,
			values string,
		) (
			result wittypes.ActionResult,
			err error,
		)
	}
	Intents interface {
		reading.Operations
		operation.SpaceIntents
	}
	Starter operation.SpaceStarter
	Settler operation.SpaceSettler
	Spaces  interface {
		relocationport.MoveSpaces
		obligationport.DueSpaces
	}
	Records operation.SpaceRecords
	Owners  spaceport.SpaceExtensions
	Bus     obligationport.DueBus
}
