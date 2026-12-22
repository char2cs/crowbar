package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type Mover struct {
	folders    MoveFolders
	places     MovePlaces
	threads    MoveThreads
	spaces     MoveSpaces
	extensions MoveExtensions
	owners     ruleOwners
	actions    ExtensionActions
	working    threadview.Working
}

func NewMover(
	folders MoveFolders,
	places MovePlaces,
	threads MoveThreads,
	spaces MoveSpaces,
	extensions MoveExtensions,
	owners ruleOwners,
	actions ExtensionActions,
	working threadview.Working,
) *Mover {
	return &Mover{
		folders:    folders,
		places:     places,
		threads:    threads,
		spaces:     spaces,
		extensions: extensions,
		owners:     owners,
		actions:    actions,
		working:    working,
	}
}
