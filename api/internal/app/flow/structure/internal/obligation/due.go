package obligation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/obligation/port"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	dueSubscriber    = "structure-due"
	prepareKeySuffix = "/prepare"
)

type due struct {
	bus        port.DueBus
	moves      Moves
	threads    port.DueThreads
	extensions port.DueExtensions
	folders    port.DueFolders
	spaces     port.DueSpaces
	family     port.DueFamily

	reactions map[event.Name]func(ctx context.Context, fact event.Fact) error
}

func New(
	bus port.DueBus,
	moves Moves,
	threads port.DueThreads,
	extensions port.DueExtensions,
	folders port.DueFolders,
	spaces port.DueSpaces,
	family port.DueFamily,
) (
	follower Follower,
) {
	d := &due{
		bus:        bus,
		moves:      moves,
		threads:    threads,
		extensions: extensions,
		folders:    folders,
		spaces:     spaces,
		family:     family,
	}
	d.reactions = map[event.Name]func(ctx context.Context, fact event.Fact) error{
		event.ThreadMoveDue: d.runDue,
		event.FolderChanged: d.applyWaiting,
		event.FolderDeleted: d.failWaiting,
	}
	return d
}

func (d *due) Start(
	ctx context.Context,
) error {
	if err := d.bus.Follow(ctx, dueSubscriber, d.handle); err != nil {
		return fmt.Errorf("structure: due: subscribe: %w", err)
	}
	return nil
}

func (d *due) handle(
	ctx context.Context,
	fact event.Fact,
) error {
	react, known := d.reactions[fact.Name]
	if !known {
		return nil
	}
	return react(ctx, fact)
}

func (d *due) runDue(
	ctx context.Context,
	fact event.Fact,
) error {
	var raised dueFact
	if err := json.Unmarshal(fact.Payload, &raised); err != nil {
		return fmt.Errorf("structure: due: decode move-due of %s: %w", fact.Target, err)
	}
	move, open, err := d.moves.Find(ctx, raised.Thread, raised.Move)
	if err != nil {
		return fmt.Errorf("structure: due: find move %s of thread %s: %w", raised.Move, raised.Thread, err)
	}
	if !open {
		return nil
	}
	if !move.Parked {
		return d.prepareThenSettle(ctx, fact.Space, move, raised.Prepare)
	}
	return d.settle(ctx, fact.Space, move)
}

func (d *due) prepareThenSettle(
	ctx context.Context,
	space string,
	move extension.DueMove,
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

func (d *due) applyWaiting(
	ctx context.Context,
	fact event.Fact,
) error {
	waiting, err := d.moves.Waiting(ctx, fact.Space, fact.Target)
	if err != nil {
		return fmt.Errorf("structure: due: moves waiting for folder %s: %w", fact.Target, err)
	}
	waiting = slices.DeleteFunc(waiting, func(move extension.DueMove) bool {
		return !move.Parked
	})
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

func (d *due) failWaiting(
	ctx context.Context,
	fact event.Fact,
) error {
	waiting, err := d.moves.Waiting(ctx, fact.Space, fact.Target)
	if err != nil {
		return fmt.Errorf("structure: due: moves waiting for folder %s: %w", fact.Target, err)
	}
	var failures []error
	for _, move := range waiting {
		failures = append(failures, d.fail(ctx, move, goneReason()))
	}
	return errors.Join(failures...)
}

func (d *due) settle(
	ctx context.Context,
	space string,
	move extension.DueMove,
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

func (d *due) resolve(
	ctx context.Context,
	move extension.DueMove,
	state domainfolder.State,
) error {
	if state.Kind == domainfolder.StateFailed {
		return d.fail(ctx, move, state.Reason)
	}
	err := d.threads.ApplyMove(ctx, move.Thread, move.RequestID, move.Note)
	if errors.Is(err, ledgermove.ErrWaits) {
		return nil
	}
	if errors.Is(err, agent.ErrMoveTargetBusy) {
		return d.park(ctx, move)
	}
	if err != nil {
		return fmt.Errorf("structure: due: apply move %s of thread %s: %w", move.RequestID, move.Thread, err)
	}
	return nil
}

func (d *due) park(
	ctx context.Context,
	move extension.DueMove,
) error {
	if move.Parked {
		return nil
	}
	if err := d.moves.Park(ctx, move.Thread, move.RequestID, move.Note); err != nil {
		return fmt.Errorf("structure: due: park move %s of thread %s: %w", move.RequestID, move.Thread, err)
	}
	return nil
}

func (d *due) fail(
	ctx context.Context,
	move extension.DueMove,
	reason string,
) error {
	if err := d.threads.FailMove(ctx, move.Thread, move.RequestID, reason); err != nil {
		return fmt.Errorf("structure: due: fail move %s of thread %s: %w", move.RequestID, move.Thread, err)
	}
	failed := ledgermove.Move{RequestID: move.RequestID, To: move.Target, Reason: reason}
	if err := d.family.CallBack(ctx, move.Thread, failed); err != nil {
		return fmt.Errorf("structure: due: fail move %s of thread %s: %w", move.RequestID, move.Thread, err)
	}
	return nil
}

func (d *due) targetState(
	ctx context.Context,
	space string,
	target string,
) (
	state domainfolder.State,
	err error,
) {
	if target == "" {
		return domainfolder.Ready(), nil
	}
	snapshot, err := d.folders.Tree(ctx, space)
	if err != nil {
		return state, fmt.Errorf("structure: due: read tree of %s: %w", space, err)
	}
	held, found := snapshot.Tree.Folder(target)
	if !found {
		return domainfolder.Failed(goneReason()), nil
	}
	return held.State, nil
}

func (d *due) prepare(
	ctx context.Context,
	space string,
	move extension.DueMove,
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

func (d *due) callOf(
	ctx context.Context,
	space string,
	move extension.DueMove,
) (
	call shape.CallContext,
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

func (d *due) placed(
	ctx context.Context,
	space string,
	move extension.DueMove,
	call shape.CallContext,
) (
	placed shape.CallContext,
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
	call.Cwd = snapshot.Tree.PathOf(held.ID)
	if held.Owner() == domainfolder.ExtensionOwner(move.Owner) {
		call.FolderKey = shape.FolderKey(held.OwnerKey)
	}
	owned, _ := snapshot.Tree.NearestOwnedBy(domainfolder.ExtensionOwner(move.Owner), held.ID)
	call.OwnedFolder = shape.FolderKey(owned.OwnerKey)
	return call, nil
}

func goneReason() string {
	return problem.Of(agent.ErrMoveTargetGone).Message
}
