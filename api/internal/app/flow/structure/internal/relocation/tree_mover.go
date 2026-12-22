package relocation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/relocation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type treeMover struct {
	folders port.MoveFolders
	places  port.MovePlaces
	threads port.MoveThreads
	records interface {
		Get(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
	spaces     port.MoveSpaces
	extensions port.MoveExtensions
	owners     rule.Owners
	actions    interface {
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
	working threadview.Working
}

func New(
	folders port.MoveFolders,
	places port.MovePlaces,
	threads port.MoveThreads,
	records interface {
		Get(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	},
	spaces port.MoveSpaces,
	extensions port.MoveExtensions,
	owners rule.Owners,
	actions interface {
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
	},
	working threadview.Working,
) Mover {
	return &treeMover{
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
