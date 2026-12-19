package extension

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
	extensionoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
)

const operationFailed = "extension: end operation %s: %w"

type operationLedger struct {
	starter  extensionoperation.Starter
	finisher extensionoperation.Finisher
	mu       sync.Mutex
	active   map[string]extension.ID
}

func newOperationLedger(
	starter extensionoperation.Starter,
	finisher extensionoperation.Finisher,
) *operationLedger {
	return &operationLedger{starter: starter, finisher: finisher, active: map[string]extension.ID{}}
}

func (l *operationLedger) Start(
	ctx context.Context,
	owner extension.ID,
	space string,
	kind operation.Kind,
	label string,
	folder model.FolderKey,
	thread thread.ID,
	origin origin.Origin,
) (
	id string,
	err error,
) {
	id, err = l.starter.Start(ctx, owner, space, kind, label, folder, thread, origin)
	if err != nil {
		return "", err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active[id] = owner
	return id, nil
}

func (l *operationLedger) Succeed(
	ctx context.Context,
	id string,
	text string,
) error {
	l.release(id)
	return l.finisher.Succeed(ctx, id, text)
}

func (l *operationLedger) Fail(
	ctx context.Context,
	id string,
	reason string,
) error {
	l.release(id)
	return l.finisher.Fail(ctx, id, reason)
}

func (l *operationLedger) end(
	ctx context.Context,
	owner extension.ID,
	name string,
) error {
	var failures []error
	for _, id := range l.take(owner) {
		if err := l.finisher.Fail(ctx, id, fmt.Sprintf(offReason, name)); err != nil {
			failures = append(failures, fmt.Errorf(operationFailed, id, err))
		}
	}
	return errors.Join(failures...)
}

func (l *operationLedger) take(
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

func (l *operationLedger) release(
	id string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.active, id)
}
