package newthread

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const failedThread = "failed"

type Retry struct {
	reader   RetryReader
	attempts RetryAttempts
	threads  RetryThreads
	retrier  interface {
		Retry(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	}
	driver  *RetryDriver
	starter RetryStarter
	failer  RetryFailer

	mu sync.Mutex
}

func NewRetry(
	reader RetryReader,
	attempts RetryAttempts,
	threads RetryThreads,
	retrier interface {
		Retry(
			ctx context.Context,
			id string,
		) (
			agent.Thread,
			error,
		)
	},
	driver *RetryDriver,
	starter RetryStarter,
	failer RetryFailer,
) *Retry {
	return &Retry{
		reader:   reader,
		attempts: attempts,
		threads:  threads,
		retrier:  retrier,
		driver:   driver,
		starter:  starter,
		failer:   failer,
	}
}

func (r *Retry) Run(
	ctx context.Context,
	in RetryInput,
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
			return agent.Thread{}, errors.Join(err, r.failer.Run(ctx, in.Thread, err))
		}
	}
	return r.threads.Get(ctx, in.Thread)
}

func (r *Retry) begin(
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

func (r *Retry) attempt(
	ctx context.Context,
	in RetryInput,
) error {
	op, err := r.load(ctx, in.Thread)
	if err != nil {
		return err
	}
	req, err := requestOf(op)
	if err != nil {
		return err
	}
	if err := r.revive(ctx, in.Thread); err != nil {
		return err
	}
	folder, err := r.driver.Drive(ctx, in, op, req)
	if err != nil {
		return err
	}
	if _, err := r.starter.Run(ctx, StartInput{Space: req.Space, Thread: in.Thread, Folder: folder}); err != nil {
		return fmt.Errorf("newthread: retry %s: %w", in.Thread, err)
	}
	return nil
}

func (r *Retry) revive(
	ctx context.Context,
	id string,
) error {
	held, err := r.threads.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("newthread: retry %s: read thread: %w", id, err)
	}
	if held.State != failedThread {
		return nil
	}
	if _, err := r.retrier.Retry(ctx, id); err != nil {
		return fmt.Errorf("newthread: retry %s: reopen thread: %w", id, err)
	}
	return nil
}

func (r *Retry) load(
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

func requestOf(
	op domainoperation.Operation,
) (
	req CreateRequest,
	err error,
) {
	if op.Action == nil {
		return CreateRequest{}, fmt.Errorf("newthread: retry %s: %w", op.ID, ErrNoIntent)
	}
	if err := json.Unmarshal(op.Action.Values, &req); err != nil {
		return CreateRequest{}, fmt.Errorf("newthread: retry %s: intent: %w", op.ID, err)
	}
	req.ID = op.ID
	req.Space = op.Space
	return req, nil
}
