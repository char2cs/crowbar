package reconcile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	offMessage      = "%s is off"
	approvalMessage = "%s needs approval in Settings › Extensions"
)

var errNoIntent = errors.New("operation holds no intent")

type BootOperations struct {
	unfinished BootOpUnfinished
	reader     BootOpReader
	attempts   StoredAttempts
	settler    BootOpSettler
	deletions  BootOpDeletions
	threads    BootOpThreads
	minter     interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	}
	folders  StoredFolders
	owners   BootOpOwners
	resumer  BootOpResumer
	recovery BootOpRecover
}

func NewBootOperations(
	unfinished BootOpUnfinished,
	reader BootOpReader,
	attempts StoredAttempts,
	settler BootOpSettler,
	deletions BootOpDeletions,
	threads BootOpThreads,
	minter interface {
		Create(
			ctx context.Context,
			spec agent.ThreadSpec,
		) (
			agent.Thread,
			error,
		)
		Fail(
			ctx context.Context,
			id string,
			reason string,
		) (
			agent.Thread,
			error,
		)
	},
	folders StoredFolders,
	owners BootOpOwners,
	resumer BootOpResumer,
	recovery BootOpRecover,
) (
	o *BootOperations,
) {
	return &BootOperations{
		unfinished: unfinished,
		reader:     reader,
		attempts:   attempts,
		settler:    settler,
		deletions:  deletions,
		threads:    threads,
		minter:     minter,
		folders:    folders,
		owners:     owners,
		resumer:    resumer,
		recovery:   recovery,
	}
}

func (o *BootOperations) Run(
	ctx context.Context,
) error {
	unfinished, err := o.unfinished.Unfinished(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: operations: list unfinished: %w", err)
	}
	live, cancelErr := o.cancelDeleted(ctx, unfinished)
	creates, _ := split(live, isCreate)
	return errors.Join(cancelErr, o.settleCreates(ctx, creates))
}

func (o *BootOperations) Resume(
	ctx context.Context,
) error {
	unfinished, err := o.unfinished.Unfinished(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: operations: list unfinished: %w", err)
	}
	live, err := o.withoutDeleted(ctx, unfinished)
	_, others := split(live, isCreate)
	removals, rest := split(others, isRemoval)
	return errors.Join(
		err,
		o.resume(ctx, removals, rest),
		o.recovery.Run(ctx),
	)
}

func isCreate(
	op domainoperation.Operation,
) bool {
	return op.Kind == domainoperation.ThreadCreate
}

func split(
	operations []domainoperation.Operation,
	matches func(op domainoperation.Operation) bool,
) (
	matched []domainoperation.Operation,
	rest []domainoperation.Operation,
) {
	for _, op := range operations {
		if matches(op) {
			matched = append(matched, op)
			continue
		}
		rest = append(rest, op)
	}
	return matched, rest
}

func (o *BootOperations) reopen(
	ctx context.Context,
	id string,
) error {
	if _, err := o.attempts.BeginAttempt(ctx, id); err != nil {
		return fmt.Errorf("reconcile: operations %s: begin attempt: %w", id, err)
	}
	return nil
}

func (o *BootOperations) cancel(
	ctx context.Context,
	id string,
) error {
	if err := o.reopen(ctx, id); err != nil {
		return err
	}
	if _, err := o.settler.Cancel(ctx, id); err != nil {
		return fmt.Errorf("reconcile: operations %s: cancel: %w", id, err)
	}
	return nil
}

func (o *BootOperations) finish(
	ctx context.Context,
	id string,
) error {
	if err := o.reopen(ctx, id); err != nil {
		return err
	}
	if _, err := o.settler.Finish(ctx, id); err != nil {
		return fmt.Errorf("reconcile: operations %s: finish: %w", id, err)
	}
	return nil
}

func (o *BootOperations) fail(
	ctx context.Context,
	id string,
	cause error,
) error {
	if err := o.reopen(ctx, id); err != nil {
		return err
	}
	if _, err := o.settler.Fail(ctx, id, cause); err != nil {
		return fmt.Errorf("reconcile: operations %s: fail: %w", id, err)
	}
	return nil
}

func (o *BootOperations) cancelDeleted(
	ctx context.Context,
	operations []domainoperation.Operation,
) (
	live []domainoperation.Operation,
	err error,
) {
	var failures []error
	for _, op := range operations {
		gone, goneErr := o.namesDeletedThread(ctx, op)
		switch {
		case goneErr != nil:
			failures = append(failures, goneErr)
		case gone:
			failures = append(failures, o.cancel(ctx, op.ID))
		default:
			live = append(live, op)
		}
	}
	return live, errors.Join(failures...)
}

func (o *BootOperations) withoutDeleted(
	ctx context.Context,
	operations []domainoperation.Operation,
) (
	live []domainoperation.Operation,
	err error,
) {
	var failures []error
	for _, op := range operations {
		gone, goneErr := o.namesDeletedThread(ctx, op)
		failures = append(failures, goneErr)
		if goneErr == nil && !gone {
			live = append(live, op)
		}
	}
	return live, errors.Join(failures...)
}

func (o *BootOperations) namesDeletedThread(
	ctx context.Context,
	op domainoperation.Operation,
) (
	gone bool,
	err error,
) {
	if op.Thread == "" {
		return false, nil
	}
	gone, err = o.deletions.Deleted(ctx, op.Thread.String())
	if err != nil {
		return false, fmt.Errorf("reconcile: operations %s: read thread %s: %w", op.ID, op.Thread, err)
	}
	return gone, nil
}

func (o *BootOperations) settleCreates(
	ctx context.Context,
	creates []domainoperation.Operation,
) error {
	var failures []error
	for _, op := range creates {
		failures = append(failures, o.restoreThread(ctx, op))
	}
	return errors.Join(failures...)
}

func (o *BootOperations) restoreThread(
	ctx context.Context,
	op domainoperation.Operation,
) error {
	_, err := o.threads.Get(ctx, op.Thread.String())
	if err == nil {
		return nil
	}
	if problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("reconcile: operations %s: read thread %s: %w", op.ID, op.Thread, err)
	}
	spec, err := threadSpecOf(op)
	if err != nil {
		return fmt.Errorf("reconcile: operations %s: %w", op.ID, err)
	}
	if _, err := o.minter.Create(ctx, spec); err != nil {
		return fmt.Errorf("reconcile: operations %s: create thread %s: %w", op.ID, op.Thread, err)
	}
	if _, err := o.minter.Fail(ctx, op.Thread.String(), restartReason); err != nil {
		return fmt.Errorf("reconcile: operations %s: fail thread %s: %w", op.ID, op.Thread, err)
	}
	return nil
}

func threadSpecOf(
	op domainoperation.Operation,
) (
	spec agent.ThreadSpec,
	err error,
) {
	if op.Action == nil {
		return agent.ThreadSpec{}, errNoIntent
	}
	var intent bootIntent
	if err := json.Unmarshal(op.Action.Values, &intent); err != nil {
		return agent.ThreadSpec{}, fmt.Errorf("decode intent: %w", err)
	}
	return agent.ThreadSpec{
		ID:           op.Thread.String(),
		SpaceID:      op.Space,
		Folder:       intent.Folder,
		ParentThread: intent.ParentThread,
		Prompt:       intent.Prompt,
		ProviderID:   intent.Provider,
		Surface:      intent.Surface,
	}, nil
}

func (o *BootOperations) resume(
	ctx context.Context,
	removals []domainoperation.Operation,
	rest []domainoperation.Operation,
) error {
	if len(removals) == 0 {
		return nil
	}
	refused, resumable, err := o.vet(ctx, removals)
	failures := []error{err}
	for _, refusal := range refused {
		failures = append(failures, o.fail(ctx, refusal.op.ID, refusal.cause))
		failures = append(failures, o.endInside(ctx, refusal, rest))
	}
	failures = append(failures, o.resumer.Resume(ctx))
	for _, op := range resumable {
		failures = append(failures, o.followInside(ctx, op, rest))
	}
	return errors.Join(failures...)
}

func (o *BootOperations) vet(
	ctx context.Context,
	removals []domainoperation.Operation,
) (
	refused []bootRefusal,
	resumable []domainoperation.Operation,
	err error,
) {
	var failures []error
	for _, op := range removals {
		cause, vetErr := o.refusalOf(ctx, op)
		switch {
		case vetErr != nil:
			failures = append(failures, vetErr)
		case cause != nil:
			refused = append(refused, bootRefusal{op: op, cause: cause})
		default:
			resumable = append(resumable, op)
		}
	}
	return refused, resumable, errors.Join(failures...)
}

func (o *BootOperations) refusalOf(
	ctx context.Context,
	op domainoperation.Operation,
) (
	cause error,
	err error,
) {
	snapshot, err := o.folders.Tree(ctx, op.Space)
	if err != nil {
		return nil, fmt.Errorf("reconcile: operations %s: read tree: %w", op.ID, err)
	}
	held, found := snapshot.Tree.Folder(op.Folder)
	if !found || held.Owner().IsUser() {
		return nil, nil
	}
	standing, err := o.owners.Standing(ctx, extension.ID(held.Owner().String()))
	if err != nil {
		return nil, fmt.Errorf("reconcile: operations %s: read owner %s: %w", op.ID, held.Owner(), err)
	}
	return standingRefusal(standing), nil
}

func standingRefusal(
	standing BootOpStanding,
) error {
	if !standing.On {
		return problem.New(problem.FailedDependency, fmt.Sprintf(offMessage, standing.Name))
	}
	if !standing.Approved {
		return problem.New(problem.Forbidden, fmt.Sprintf(approvalMessage, standing.Name))
	}
	return nil
}

func (o *BootOperations) endInside(
	ctx context.Context,
	refusal bootRefusal,
	rest []domainoperation.Operation,
) error {
	inner, err := o.insideOf(ctx, refusal.op, rest)
	failures := []error{err}
	for _, op := range inner {
		failures = append(failures, o.fail(ctx, op.ID, refusal.cause))
	}
	return errors.Join(failures...)
}

func (o *BootOperations) followInside(
	ctx context.Context,
	op domainoperation.Operation,
	rest []domainoperation.Operation,
) error {
	final, err := o.reader.Get(ctx, op.ID)
	if err != nil {
		return fmt.Errorf("reconcile: operations %s: read: %w", op.ID, err)
	}
	if final == nil || !concluded(final.State) {
		return nil
	}
	inner, err := o.insideOf(ctx, op, rest)
	failures := []error{err}
	for _, held := range inner {
		failures = append(failures, o.mirror(ctx, held.ID, *final))
	}
	return errors.Join(failures...)
}

func (o *BootOperations) mirror(
	ctx context.Context,
	id string,
	final domainoperation.Operation,
) error {
	if final.State == domainoperation.Succeeded {
		return o.finish(ctx, id)
	}
	if final.State == domainoperation.Cancelled {
		return o.cancel(ctx, id)
	}
	return o.fail(ctx, id, causeOf(final))
}

func causeOf(
	final domainoperation.Operation,
) error {
	if final.Error == nil {
		return problem.New(problem.Conflict, restartReason)
	}
	return problem.New(final.Error.Code, final.Error.Message)
}

func concluded(
	state domainoperation.State,
) bool {
	return state == domainoperation.Succeeded || state == domainoperation.Failed || state == domainoperation.Cancelled
}

func (o *BootOperations) insideOf(
	ctx context.Context,
	root domainoperation.Operation,
	rest []domainoperation.Operation,
) (
	inner []domainoperation.Operation,
	err error,
) {
	if len(rest) == 0 {
		return nil, nil
	}
	snapshot, err := o.folders.Tree(ctx, root.Space)
	if err != nil {
		return nil, fmt.Errorf("reconcile: operations %s: read tree: %w", root.ID, err)
	}
	for _, candidate := range rest {
		if inside(snapshot.Tree, root, candidate) {
			inner = append(inner, candidate)
		}
	}
	return inner, nil
}

func inside(
	tree tree.Tree,
	root domainoperation.Operation,
	candidate domainoperation.Operation,
) bool {
	if candidate.Space != root.Space {
		return false
	}
	if root.Folder == "" {
		return true
	}
	held, found := tree.Folder(candidate.Folder)
	return found && within(tree, held, root.Folder)
}
