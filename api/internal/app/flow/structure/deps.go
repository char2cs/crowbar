package structure

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/creation"
	namingport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/naming/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation"
	obligationport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/ordering"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/reading"
	relocationport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/port"
	removalport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/retrial"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/operation"
	spaceport "github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/space/port"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type Deps struct {
	Folders interface {
		reading.Folders
		creation.Folders
		namingport.RenameFolders
		relocationport.MoveFolders
		ordering.Folders
		removalport.DeleteFolders
		spaceport.SpaceFolders
		obligationport.DueFolders
	}
	Threads interface {
		reading.Threads
		removalport.DeleteThreads
		spaceport.SpaceThreads
		threadview.Working
		relocationport.MoveRecords
	}
	Editor    spaceport.SpaceEditor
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
		namingport.RenameExtensions
		retrial.Extensions
	}
	Action interface {
		obligationport.DueExtensions
		namingport.RenameActions
		relocationport.MoveActions
		retrial.Actions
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
