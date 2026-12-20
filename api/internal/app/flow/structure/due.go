package structure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const (
	dueSubscriber    = "structure-due"
	prepareKeySuffix = "/prepare"
	targetGone       = "The folder this chat was moving to is gone"
)

type Due struct {
	bus        DueBus
	moves      DueMoves
	threads    DueThreads
	extensions DueExtensions
	folders    DueFolders
	spaces     DueSpaces

	reactions map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func NewDue(
	bus DueBus,
	moves DueMoves,
	threads DueThreads,
	extensions DueExtensions,
	folders DueFolders,
	spaces DueSpaces,
) (
	d *Due,
) {
	d = &Due{
		bus:        bus,
		moves:      moves,
		threads:    threads,
		extensions: extensions,
		folders:    folders,
		spaces:     spaces,
	}
	d.reactions = map[event.Name]func(ctx context.Context, fact event.Fact) error{
		event.ThreadMoveDue: d.runDue,
		event.FolderChanged: d.applyWaiting,
	}
	return d
}

func (d *Due) Start(
	ctx context.Context,
) error {
	if err := d.bus.Follow(ctx, dueSubscriber, d.handle); err != nil {
		return fmt.Errorf("structure: due: subscribe: %w", err)
	}
	return nil
}

func (d *Due) handle(
	ctx context.Context,
	fact event.Fact,
) error {
	react, known := d.reactions[fact.Name]
	if !known {
		return nil
	}
	return react(ctx, fact)
}

func (d *Due) runDue(
	ctx context.Context,
	fact event.Fact,
) error {
	var due dueFact
	if err := json.Unmarshal(fact.Payload, &due); err != nil {
		return fmt.Errorf("structure: due: decode move-due of %s: %w", fact.Target, err)
	}
	move, open, err := d.moves.Find(ctx, due.Thread, due.Move)
	if err != nil {
		return fmt.Errorf("structure: due: find move %s of thread %s: %w", due.Move, due.Thread, err)
	}
	if !open {
		return nil
	}
	if !move.Parked {
		return d.prepareThenSettle(ctx, fact.Space, move, due.Prepare)
	}
	return d.settle(ctx, fact.Space, move)
}

func (d *Due) prepareThenSettle(
	ctx context.Context,
	space string,
	move DueMove,
	action string,
) error {
	note, reason, err := d.prepare(ctx, space, move, action)
	if err != nil {
		return err
	}
	if reason != "" {
		return d.fail(ctx, move, reason)
	}
	move.Note = note
	return d.settle(ctx, space, move)
}

func (d *Due) applyWaiting(
	ctx context.Context,
	fact event.Fact,
) error {
	waiting, err := d.moves.Waiting(ctx, fact.Space, fact.Target)
	if err != nil {
		return fmt.Errorf("structure: due: moves waiting for folder %s: %w", fact.Target, err)
	}
	if len(waiting) == 0 {
		return nil
	}
	state, err := d.targetState(ctx, fact.Space, fact.Target)
	if err != nil {
		return err
	}
	if state.Kind == domainfolder.StateBusy {
		return nil
	}
	var failures []error
	for _, move := range waiting {
		failures = append(failures, d.resolve(ctx, move, state))
	}
	return errors.Join(failures...)
}

func (d *Due) settle(
	ctx context.Context,
	space string,
	move DueMove,
) error {
	state, err := d.targetState(ctx, space, move.Target)
	if err != nil {
		return err
	}
	if state.Kind == domainfolder.StateBusy {
		return d.park(ctx, move)
	}
	return d.resolve(ctx, move, state)
}

func (d *Due) resolve(
	ctx context.Context,
	move DueMove,
	state domainfolder.State,
) error {
	if state.Kind == domainfolder.StateFailed {
		return d.fail(ctx, move, state.Reason)
	}
	err := d.threads.ApplyMove(ctx, move.Thread, move.RequestID, move.Note)
	if errors.Is(err, ledger.ErrMoveWaits) {
		return nil
	}
	if err != nil {
		return d.fail(ctx, move, problem.Of(err).Message)
	}
	return nil
}

func (d *Due) park(
	ctx context.Context,
	move DueMove,
) error {
	if move.Parked {
		return nil
	}
	if err := d.moves.Park(ctx, move.Thread, move.RequestID, move.Note); err != nil {
		return fmt.Errorf("structure: due: park move %s of thread %s: %w", move.RequestID, move.Thread, err)
	}
	return nil
}

func (d *Due) fail(
	ctx context.Context,
	move DueMove,
	reason string,
) error {
	if err := d.threads.FailMove(ctx, move.Thread, move.RequestID, reason); err != nil {
		return fmt.Errorf("structure: due: fail move %s of thread %s: %w", move.RequestID, move.Thread, err)
	}
	return nil
}

func (d *Due) targetState(
	ctx context.Context,
	space string,
	target string,
) (
	state domainfolder.State,
	err error,
) {
	snapshot, err := d.folders.Tree(ctx, space)
	if err != nil {
		return state, fmt.Errorf("structure: due: read tree of %s: %w", space, err)
	}
	held, found := snapshot.Tree.Folder(target)
	if !found {
		return domainfolder.Failed(targetGone), nil
	}
	return held.State, nil
}

func (d *Due) prepare(
	ctx context.Context,
	space string,
	move DueMove,
	action string,
) (
	note string,
	reason string,
	err error,
) {
	call, err := d.callOf(ctx, space, move)
	if err != nil {
		return "", "", err
	}
	result, err := d.extensions.Prepare(ctx, move.Owner, action, move.Origin, call, move.Values)
	if err != nil {
		return "", problem.Of(err).Message, nil
	}
	if result.Value == "" {
		return "", "", nil
	}
	var returned dueNote
	if err := json.Unmarshal([]byte(result.Value), &returned); err != nil {
		return "", fmt.Sprintf("%s returned an unreadable result: %v", action, err), nil
	}
	return returned.Note, "", nil
}

func (d *Due) callOf(
	ctx context.Context,
	space string,
	move DueMove,
) (
	call extension.CallContext,
	err error,
) {
	held, err := d.spaces.Get(ctx, space)
	if err != nil {
		return call, fmt.Errorf("structure: due: read space %s: %w", space, err)
	}
	key, err := idempotency.NewKey(move.RequestID + prepareKeySuffix)
	if err != nil {
		return call, fmt.Errorf("structure: due: key of move %s: %w", move.RequestID, err)
	}
	call.SpaceID = held.ID
	call.SpaceRoot = held.Root
	call.ThreadID = thread.ID(move.Thread)
	call.IdempotencyKey = key
	return d.placed(ctx, space, move, call)
}

func (d *Due) placed(
	ctx context.Context,
	space string,
	move DueMove,
	call extension.CallContext,
) (
	placed extension.CallContext,
	err error,
) {
	snapshot, err := d.folders.Tree(ctx, space)
	if err != nil {
		return call, fmt.Errorf("structure: due: read tree of %s: %w", space, err)
	}
	placement, found := snapshot.Tree.Placement(thread.ID(move.Thread))
	if !found {
		return call, nil
	}
	held, found := snapshot.Tree.Folder(placement.Folder)
	if !found {
		return call, nil
	}
	call.FolderID = held.ID
	call.Cwd = held.Path
	if held.Owner() == domainfolder.ExtensionOwner(move.Owner) {
		call.FolderKey = extension.FolderKey(held.OwnerKey)
	}
	call.OwnedFolder = ownedKeyOf(snapshot.Tree, held, move.Owner)
	return call, nil
}

func ownedKeyOf(
	tree tree.Tree,
	from domainfolder.Folder,
	owner domainextension.ID,
) extension.FolderKey {
	current := from
	for range len(tree.Folders()) {
		if current.Owner() == domainfolder.ExtensionOwner(owner) {
			return extension.FolderKey(current.OwnerKey)
		}
		parent, exists := tree.Folder(current.Parent)
		if !exists {
			return ""
		}
		current = parent
	}
	return ""
}
