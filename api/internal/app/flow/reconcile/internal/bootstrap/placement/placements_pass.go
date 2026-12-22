package placement

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/placement/port"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type placementsPass struct {
	spaces     port.BootPlaceSpaces
	tree       port.BootPlaceTree
	threads    port.BootPlaceThreads
	operations port.BootPlaceOperations
	locator    port.BootPlaceLocator
	rows       port.BootPlaceRows
	working    threadview.Working
}

func New(
	spaces port.BootPlaceSpaces,
	layout port.BootPlaceTree,
	threads port.BootPlaceThreads,
	operations port.BootPlaceOperations,
	locator port.BootPlaceLocator,
	rows port.BootPlaceRows,
	working threadview.Working,
) BootPlacements {
	return &placementsPass{
		spaces:     spaces,
		tree:       layout,
		threads:    threads,
		operations: operations,
		locator:    locator,
		rows:       rows,
		working:    working,
	}
}

func (p *placementsPass) Run(
	ctx context.Context,
) error {
	spaces, err := p.spaces.List(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: placements: list spaces: %w", err)
	}
	operations, err := p.operations.Snapshot(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: placements: list operations: %w", err)
	}
	var failures []error
	for _, held := range spaces {
		failures = append(failures, p.settle(ctx, held.ID, operations))
	}
	return errors.Join(failures...)
}

func (p *placementsPass) settle(
	ctx context.Context,
	spaceID string,
	operations []domainoperation.Operation,
) error {
	threads, err := p.threads.List(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("reconcile: placements: list threads of %s: %w", spaceID, err)
	}
	snapshot, err := p.tree.Tree(ctx, spaceID)
	if err != nil {
		return fmt.Errorf("reconcile: placements: read tree of %s: %w", spaceID, err)
	}
	known := make([]thread.ID, 0, len(threads))
	var failures []error
	for _, held := range threads {
		known = append(known, thread.ID(held.ID))
		if _, placed := snapshot.Tree.Placement(thread.ID(held.ID)); !placed {
			failures = append(failures, p.place(ctx, spaceID, snapshot.Tree, held, operations))
		}
	}
	return errors.Join(append(failures, p.dropOrphans(ctx, spaceID, known))...)
}

func (p *placementsPass) place(
	ctx context.Context,
	spaceID string,
	layout tree.Tree,
	held agent.Thread,
	operations []domainoperation.Operation,
) error {
	target, err := p.target(ctx, spaceID, layout, held, operations)
	if err != nil {
		return err
	}
	at := domainfolder.Placement{Folder: target, Order: len(layout.Children(target))}
	if err := p.rows.Place(ctx, spaceID, thread.ID(held.ID), at, p.working); err != nil {
		return fmt.Errorf("reconcile: placements: place thread %s: %w", held.ID, err)
	}
	return nil
}

func (p *placementsPass) target(
	ctx context.Context,
	spaceID string,
	layout tree.Tree,
	held agent.Thread,
	operations []domainoperation.Operation,
) (
	target string,
	err error,
) {
	if held.Cwd == "" {
		return createdFrom(layout, held.ID, operations), nil
	}
	found, ok, err := p.locator.FolderByPath(ctx, spaceID, held.Cwd)
	if err != nil {
		return "", fmt.Errorf("reconcile: placements: find folder of %s: %w", held.Cwd, err)
	}
	if !ok {
		return "", nil
	}
	return found.ID, nil
}

func createdFrom(
	layout tree.Tree,
	threadID string,
	operations []domainoperation.Operation,
) string {
	at := slices.IndexFunc(operations, func(op domainoperation.Operation) bool {
		_, known := layout.Folder(op.Folder)
		return op.Kind == domainoperation.ThreadCreate && op.Thread.String() == threadID && known
	})
	if at < 0 {
		return ""
	}
	return operations[at].Folder
}

func (p *placementsPass) dropOrphans(
	ctx context.Context,
	spaceID string,
	known []thread.ID,
) error {
	orphans, err := p.rows.RowsWithoutThread(ctx, spaceID, known)
	if err != nil {
		return fmt.Errorf("reconcile: placements: find rows without thread in %s: %w", spaceID, err)
	}
	var failures []error
	for _, orphan := range orphans {
		if err := p.rows.Drop(ctx, spaceID, orphan, p.working); err != nil {
			failures = append(failures, fmt.Errorf("reconcile: placements: drop row of %s: %w", orphan, err))
		}
	}
	return errors.Join(failures...)
}
