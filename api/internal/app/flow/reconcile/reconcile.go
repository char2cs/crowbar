package reconcile

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const subscriber = "reconcile"

type Reconcile struct {
	bus             Bus
	spaces          PathSpaces
	lapseOperations LapseOperations
	lapseFolders    LapseFolders
	lapseThreads    LapseThreads
	pathFolders     PathFolders
	paths           PathStat
	threadOps       ThreadOperations
	decorations     RemovedDecorations
	terminals       RemovedTerminals
	deleted         *removedThreads

	reactions map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func New(
	bus Bus,
	spaces PathSpaces,
	lapseOperations LapseOperations,
	lapseFolders LapseFolders,
	lapseThreads LapseThreads,
	pathFolders PathFolders,
	paths PathStat,
	threadOps ThreadOperations,
	decorations RemovedDecorations,
	terminals RemovedTerminals,
) (
	r *Reconcile,
) {
	r = &Reconcile{
		bus:             bus,
		spaces:          spaces,
		lapseOperations: lapseOperations,
		lapseFolders:    lapseFolders,
		lapseThreads:    lapseThreads,
		pathFolders:     pathFolders,
		paths:           paths,
		threadOps:       threadOps,
		decorations:     decorations,
		terminals:       terminals,
		deleted:         newRemovedThreads(),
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
	if err := r.bus.Subscribe(ctx, subscriber, map[string]int64{}, r.handle); err != nil {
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
