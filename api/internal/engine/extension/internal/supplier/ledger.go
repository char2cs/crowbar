package supplier

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	portoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

const (
	operationFailed = "extension: end operation %s: %w"
	endReason       = "%s is off"
)

type Ledger interface {
	portoperation.Starter
	portoperation.Finisher

	End(
		ctx context.Context,
		owner extension.ID,
		name string,
	) error

	Take(
		owner extension.ID,
	) (
		ids []string,
	)
}

type ledger struct {
	starter  portoperation.Starter
	finisher portoperation.Finisher
	mu       sync.Mutex
	active   map[string]extension.ID
}

func NewLedger(
	starter portoperation.Starter,
	finisher portoperation.Finisher,
) Ledger {
	return &ledger{starter: starter, finisher: finisher, active: map[string]extension.ID{}}
}

func (l *ledger) Start(
	ctx context.Context,
	owner extension.ID,
	space string,
	kind operation.Kind,
	label string,
	folder model.FolderKey,
	threadID thread.ID,
	source origin.Origin,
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

func (l *ledger) Succeed(
	ctx context.Context,
	id string,
	text string,
) error {
	l.release(id)
	return l.finisher.Succeed(ctx, id, text)
}

func (l *ledger) Fail(
	ctx context.Context,
	id string,
	reason string,
) error {
	l.release(id)
	return l.finisher.Fail(ctx, id, reason)
}

func (l *ledger) End(
	ctx context.Context,
	owner extension.ID,
	name string,
) error {
	var failures []error
	for _, id := range l.Take(owner) {
		if err := l.finisher.Fail(ctx, id, fmt.Sprintf(endReason, name)); err != nil {
			failures = append(failures, fmt.Errorf(operationFailed, id, err))
		}
	}
	return errors.Join(failures...)
}

func (l *ledger) Take(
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

func (l *ledger) release(
	id string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.active, id)
}
