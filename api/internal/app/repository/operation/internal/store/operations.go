package store

import (
	"context"
	"fmt"

	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Operations struct {
	rows adapterstore.ScopedStore[row, string]
}

func (o Operations) ByID(
	ctx context.Context,
	id string,
) (
	op *domainoperation.Operation,
	err error,
) {
	found, err := o.rows.FindByKey(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: find %s: %w", id, err)
	}
	if found == nil {
		return nil, nil
	}
	mapped, err := found.toOperation()
	if err != nil {
		return nil, fmt.Errorf("repository/operation: decode %s: %w", id, err)
	}
	return &mapped, nil
}

func (o Operations) All(
	ctx context.Context,
) (
	ops []domainoperation.Operation,
	err error,
) {
	rows, err := o.rows.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("repository/operation: list: %w", err)
	}
	return decodeAll(rows)
}

func (o Operations) Unfinished(
	ctx context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	var unfinished []row
	for _, match := range unfinishedMatches() {
		found, err := o.rows.FindWhere(ctx, match)
		if err != nil {
			return nil, fmt.Errorf("repository/operation: list unfinished: %w", err)
		}
		unfinished = append(unfinished, found...)
	}
	return decodeAll(unfinished)
}

func (o Operations) Retryable(
	ctx context.Context,
	kind domainoperation.Kind,
	thread domainthread.ID,
) (
	[]domainoperation.Operation,
	error,
) {
	var retryable []row
	for _, state := range domainoperation.RetryableStates() {
		match := row{Kind: string(kind), Thread: string(thread), State: string(state)}
		found, err := o.rows.FindWhere(ctx, match)
		if err != nil {
			return nil, fmt.Errorf("repository/operation: list retryable: %w", err)
		}
		retryable = append(retryable, found...)
	}
	return decodeAll(retryable)
}

func unfinishedMatches() []row {
	matches := []row{
		{State: string(domainoperation.Lapsed)},
		{State: string(domainoperation.Failed), Kind: domainoperation.ThreadCreate.String()},
	}
	for _, state := range domainoperation.OpenStates() {
		matches = append(matches, row{State: string(state)})
	}
	return matches
}

func (o Operations) Open(
	ctx context.Context,
	kind domainoperation.Kind,
	space string,
) (
	[]domainoperation.Operation,
	error,
) {
	return o.open(ctx, row{Kind: string(kind), Space: space})
}

func (o Operations) OpenOfThread(
	ctx context.Context,
	thread string,
) (
	[]domainoperation.Operation,
	error,
) {
	return o.open(ctx, row{Thread: thread})
}

func (o Operations) open(
	ctx context.Context,
	match row,
) (
	[]domainoperation.Operation,
	error,
) {
	var open []row
	for _, state := range domainoperation.OpenStates() {
		match.State = string(state)
		found, err := o.rows.FindWhere(ctx, match)
		if err != nil {
			return nil, fmt.Errorf("repository/operation: list open: %w", err)
		}
		open = append(open, found...)
	}
	return decodeAll(open)
}

func (o Operations) Atomically(
	ctx context.Context,
	fn func(tx Tx) error,
) error {
	return o.rows.Atomically(ctx, func(tx adapterstore.Tx[row, string]) error {
		return fn(Tx{rows: tx})
	})
}
