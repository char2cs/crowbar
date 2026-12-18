package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

const drainFailure = "extension: drain %s: %w"

func (e *Extension) Drain(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	running, found := e.hosts.Take(id)
	e.broker.Drain(ctx, broker.StopScope{Owner: id})
	if !found {
		return nil
	}
	if err := running.Pool.Close(ctx); err != nil {
		return fmt.Errorf(drainFailure, id, err)
	}
	return nil
}

func (e *Extension) Shutdown(
	ctx context.Context,
) error {
	e.closed.Store(true)
	e.stop()
	<-e.stopped
	failures := []error{e.inflight.MarkClean()}
	for id, running := range e.hosts.TakeAll() {
		e.broker.Drain(ctx, broker.StopScope{Owner: id})
		failures = append(failures, running.Pool.Close(ctx))
	}
	e.continuations.Shutdown()
	return errors.Join(failures...)
}
