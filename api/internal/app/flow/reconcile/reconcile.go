package reconcile

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const subscriber = "reconcile"

type Reconcile struct {
	bus             Bus
	spaces          PathSpaces
	lapseOperations LapseOperations
	lapseFolders    LapseFolders
	lapseThreads    LapseThreads
	lapseFailer     interface {
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	}
	pathFolders      PathFolders
	paths            PathStat
	threadOperations ThreadOperations
	threadCancel     ThreadCancel
	decorations      RemovedDecorations
	terminals        RemovedTerminals
	placement        ThreadPlacement
	working          threadview.Working

	reactions map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func New(
	bus Bus,
	spaces PathSpaces,
	lapseOperations LapseOperations,
	lapseFolders LapseFolders,
	lapseThreads LapseThreads,
	lapseFailer interface {
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	},
	pathFolders PathFolders,
	paths PathStat,
	threadOperations ThreadOperations,
	threadCancel ThreadCancel,
	decorations RemovedDecorations,
	terminals RemovedTerminals,
	placement ThreadPlacement,
	working threadview.Working,
) (
	r *Reconcile,
) {
	r = &Reconcile{
		bus:              bus,
		spaces:           spaces,
		lapseOperations:  lapseOperations,
		lapseFolders:     lapseFolders,
		lapseThreads:     lapseThreads,
		lapseFailer:      lapseFailer,
		pathFolders:      pathFolders,
		paths:            paths,
		threadOperations: threadOperations,
		threadCancel:     threadCancel,
		decorations:      decorations,
		terminals:        terminals,
		placement:        placement,
		working:          working,
	}
	r.reactions = map[event.Name]func(ctx context.Context, fact event.Fact) error{
		event.OperationLapsed: r.applyLapse,
		event.FsChanged:       r.detachWhenGone,
		event.ThreadDeleted:   r.settleDeletedThread,
		event.FolderDeleted:   r.settleRemovedFolder,
		event.SpaceClosed:     r.settleClosedSpace,
	}
	return r
}

func (r *Reconcile) Start(
	ctx context.Context,
) error {
	if err := r.bus.Follow(ctx, subscriber, r.handle); err != nil {
		return fmt.Errorf("reconcile: subscribe: %w", err)
	}
	return nil
}

func (r *Reconcile) handle(
	ctx context.Context,
	fact event.Fact,
) error {
	react, known := r.reactions[fact.Name]
	if !known {
		return nil
	}
	return react(ctx, fact)
}
