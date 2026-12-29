package operation

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/settlement"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/survey"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/scope"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/lookup"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type operationsPass struct {
	unfinished survey.BootOpUnfinished
	reader     survey.BootOpReader
	settling   settling
	creates    creates
	deletions  settlement.BootOpDeletions
	folders    lookup.StoredFolders
	owners     survey.BootOpOwners
	resumer    settlement.BootOpResumer
	recovery   settlement.BootOpRecover
}

func New(
	unfinished survey.BootOpUnfinished,
	reader survey.BootOpReader,
	attempts lookup.StoredAttempts,
	settler settlement.BootOpSettler,
	deletions settlement.BootOpDeletions,
	threads settlement.BootOpThreads,
	setup settlement.BootOpSetup,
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
	folders lookup.StoredFolders,
	owners survey.BootOpOwners,
	resumer settlement.BootOpResumer,
	recovery settlement.BootOpRecover,
) BootOperations {
	closing := settling{attempts: attempts, settler: settler}
	return &operationsPass{
		unfinished: unfinished,
		reader:     reader,
		settling:   closing,
		creates:    creates{settling: closing, threads: threads, setup: setup, minter: minter},
		deletions:  deletions,
		folders:    folders,
		owners:     owners,
		resumer:    resumer,
		recovery:   recovery,
	}
}

func (o *operationsPass) Run(
	ctx context.Context,
) error {
	unfinished, err := o.unfinished.Unfinished(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: operations: list unfinished: %w", err)
	}
	live, cancelErr := o.cancelDeleted(ctx, unfinished)
	started, _ := split(live, isCreate)
	return errors.Join(cancelErr, o.creates.settle(ctx, started))
}

func (o *operationsPass) Resume(
	ctx context.Context,
) error {
	unfinished, err := o.unfinished.Unfinished(ctx)
	if err != nil {
		return fmt.Errorf("reconcile: operations: list unfinished: %w", err)
	}
	live, err := o.withoutDeleted(ctx, unfinished)
	_, others := split(live, isCreate)
	removals, rest := split(others, scope.IsRemoval)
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

func (o *operationsPass) cancelDeleted(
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
			failures = append(failures, o.settling.cancel(ctx, op.ID))
		default:
			live = append(live, op)
		}
	}
	return live, errors.Join(failures...)
}

func (o *operationsPass) withoutDeleted(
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

func (o *operationsPass) namesDeletedThread(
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

func (o *operationsPass) resume(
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
		failures = append(failures, o.settling.fail(ctx, refusal.op.ID, refusal.cause))
		failures = append(failures, o.endInside(ctx, refusal, rest))
	}
	failures = append(failures, o.resumer.Resume(ctx))
	for _, op := range resumable {
		failures = append(failures, o.followInside(ctx, op, rest))
	}
	return errors.Join(failures...)
}

func (o *operationsPass) vet(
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

func (o *operationsPass) refusalOf(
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
	return survey.Refusal(standing), nil
}

func (o *operationsPass) endInside(
	ctx context.Context,
	refusal bootRefusal,
	rest []domainoperation.Operation,
) error {
	inner, err := o.insideOf(ctx, refusal.op, rest)
	failures := []error{err}
	for _, op := range inner {
		failures = append(failures, o.settling.fail(ctx, op.ID, refusal.cause))
	}
	return errors.Join(failures...)
}

func (o *operationsPass) followInside(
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

func (o *operationsPass) mirror(
	ctx context.Context,
	id string,
	final domainoperation.Operation,
) error {
	if final.State == domainoperation.Succeeded {
		return o.settling.finish(ctx, id)
	}
	if final.State == domainoperation.Cancelled {
		return o.settling.cancel(ctx, id)
	}
	return o.settling.fail(ctx, id, causeOf(final))
}

func causeOf(
	final domainoperation.Operation,
) error {
	if final.Error == nil {
		return problem.New(problem.Conflict, scope.RestartReason)
	}
	return &problem.Error{
		Code:    final.Error.Code,
		Message: final.Error.Message,
		Data:    map[string]any{problem.ExtensionDataKey: final.Error.Extension},
	}
}

func concluded(
	state domainoperation.State,
) bool {
	return state == domainoperation.Succeeded || state == domainoperation.Failed || state == domainoperation.Cancelled
}

func (o *operationsPass) insideOf(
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
		if scope.Inside(snapshot.Tree, root, candidate) {
			inner = append(inner, candidate)
		}
	}
	return inner, nil
}
