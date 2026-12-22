package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Mover struct {
	folders MoveFolders
	places  MovePlaces
	threads MoveThreads
	records interface {
		Get(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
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
	records interface {
		Get(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	},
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
		records:    records,
		spaces:     spaces,
		extensions: extensions,
		owners:     owners,
		actions:    actions,
		working:    working,
	}
}
