package retrial

import (
	"context"
	"errors"
	"fmt"
	"sync"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/step"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type retry struct {
	reader   lookup.RetryReader
	attempts lookup.RetryAttempts
	threads  lookup.RetryThreads
	retrier  interface {
		Retry(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
	driver  Driver
	starter step.RetryStarter
	failer  step.RetryFailer
	settler step.RetrySettler

	mu sync.Mutex
}

func New(
	reader lookup.RetryReader,
	attempts lookup.RetryAttempts,
	threads lookup.RetryThreads,
	retrier interface {
		Retry(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	},
	driver Driver,
	starter step.RetryStarter,
	failer step.RetryFailer,
	settler step.RetrySettler,
) Retrier {
	return &retry{
		reader:   reader,
		attempts: attempts,
		threads:  threads,
		retrier:  retrier,
		driver:   driver,
		starter:  starter,
		failer:   failer,
		settler:  settler,
	}
}

func (r *retry) Run(
	ctx context.Context,
	in input.Retry,
) (
	thread agent.Thread,
	err error,
) {
	running, err := r.begin(ctx, in.Thread)
	if err != nil {
		return agent.Thread{}, err
	}
	if !running {
		if err := r.attempt(ctx, in); err != nil {
			return agent.Thread{}, err
		}
	}
	return r.threads.Get(ctx, in.Thread)
}

func (r *retry) begin(
	ctx context.Context,
	id string,
) (
	running bool,
	err error,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	op, err := r.load(ctx, id)
	if err != nil {
		return false, err
	}
	if op.State == domainoperation.Running {
		return true, nil
	}
	if op.Kind != domainoperation.ThreadCreate || !op.State.Retryable() {
		return false, fmt.Errorf("newthread: retry %s: %w", id, ErrNotRetryable)
	}
	if _, err := r.attempts.BeginAttempt(ctx, id); err != nil {
		return false, fmt.Errorf("newthread: retry %s: begin attempt: %w", id, err)
	}
	return false, nil
}

func (r *retry) attempt(
	ctx context.Context,
	in input.Retry,
) error {
	held, err := r.threads.Get(ctx, in.Thread)
	if err != nil {
		return r.fail(ctx, in.Thread, fmt.Errorf("newthread: retry %s: read thread: %w", in.Thread, err))
	}
	if domainthread.Started(held.State) {
		return r.conclude(ctx, in.Thread)
	}
	if err := r.resume(ctx, in, held.State); err != nil {
		return r.fail(ctx, in.Thread, err)
	}
	return nil
}

func (r *retry) conclude(
	ctx context.Context,
	id string,
) error {
	_, err := r.settler.Finish(ctx, id)
	if err != nil && !errors.Is(err, problem.ErrConflict) {
		return fmt.Errorf("newthread: retry %s: finish: %w", id, err)
	}
	return nil
}

func (r *retry) fail(
	ctx context.Context,
	id string,
	cause error,
) error {
	return errors.Join(cause, r.failer.Run(ctx, id, cause))
}

func (r *retry) resume(
	ctx context.Context,
	in input.Retry,
	state string,
) error {
	op, err := r.load(ctx, in.Thread)
	if err != nil {
		return err
	}
	req, err := request.Of(op)
	if err != nil {
		return err
	}
	if err := r.revive(ctx, in.Thread, state); err != nil {
		return err
	}
	folder, err := r.driver.Drive(ctx, in, op, req)
	if err != nil {
		return err
	}
	if _, err := r.starter.Run(ctx, input.Launch{Space: req.Space, Thread: in.Thread, Folder: folder}); err != nil {
		return fmt.Errorf("newthread: retry %s: %w", in.Thread, err)
	}
	return nil
}

func (r *retry) revive(
	ctx context.Context,
	id string,
	state string,
) error {
	if state != domainthread.FailedState {
		return nil
	}
	if _, err := r.retrier.Retry(ctx, id); err != nil {
		return fmt.Errorf("newthread: retry %s: reopen thread: %w", id, err)
	}
	return nil
}

func (r *retry) load(
	ctx context.Context,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	found, err := r.reader.Get(ctx, id)
	if err != nil {
		return domainoperation.Operation{}, fmt.Errorf("newthread: retry %s: %w", id, err)
	}
	if found == nil {
		return domainoperation.Operation{}, fmt.Errorf("newthread: retry %s: %w", id, problem.ErrNotFound)
	}
	return *found, nil
}
