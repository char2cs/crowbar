package supplier

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	portoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

const (
	operationFailed = "extension: end operation %s: %w"
	endReason       = "%s is off"
)

type openOperations struct {
	portoperation.Lease
	starter  portoperation.Starter
	finisher portoperation.Finisher
	mu       sync.Mutex
	active   map[string]extension.ID
}

func NewLedger(
	starter portoperation.Starter,
	finisher portoperation.Finisher,
	lease portoperation.Lease,
) Ledger {
	return &openOperations{Lease: lease, starter: starter, finisher: finisher, active: map[string]extension.ID{}}
}

func (l *openOperations) Start(
	ctx context.Context,
	owner extension.ID,
	space string,
	kind operation.Kind,
	label string,
	folder model.FolderKey,
	threadID thread.ID,
	source event.Origin,
) (
	id string,
	err error,
) {
	id, err = l.starter.Start(ctx, owner, space, kind, label, folder, threadID, source)
	if err != nil {
		return "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active[id] = owner
	return id, nil
}

func (l *openOperations) Succeed(
	ctx context.Context,
	id string,
	text string,
) error {
	l.release(id)
	return l.finisher.Succeed(ctx, id, text)
}

func (l *openOperations) Fail(
	ctx context.Context,
	id string,
	reason string,
) error {
	l.release(id)
	return l.finisher.Fail(ctx, id, reason)
}

func (l *openOperations) Lapse(
	ctx context.Context,
	id string,
	failure problem.Problem,
) error {
	err := l.Lease.Lapse(ctx, id, failure)
	if err == nil || problem.CodeOf(err) == problem.Conflict {
		l.release(id)
	}
	return err
}

func (l *openOperations) End(
	ctx context.Context,
	owner extension.ID,
	name string,
) error {
	var failures []error
	for _, id := range l.Take(owner) {
		err := l.finisher.Fail(ctx, id, fmt.Sprintf(endReason, name))
		if err != nil && !errors.Is(err, problem.ErrConflict) {
			failures = append(failures, fmt.Errorf(operationFailed, id, err))
		}
	}
	return errors.Join(failures...)
}

func (l *openOperations) Take(
	owner extension.ID,
) (
	ids []string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for id, held := range l.active {
		if held == owner {
			ids = append(ids, id)
			delete(l.active, id)
		}
	}
	return ids
}

func (l *openOperations) release(
	id string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.active, id)
}
