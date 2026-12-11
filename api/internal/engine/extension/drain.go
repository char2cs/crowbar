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
	running, found := e.hosts.take(id)
	e.broker.Drain(ctx, broker.StopScope{Owner: id})
	if !found {
		return nil
	}
	if err := running.pool.Close(ctx); err != nil {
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
	var failures []error
	for id, running := range e.hosts.takeAll() {
		e.broker.Drain(ctx, broker.StopScope{Owner: id})
		failures = append(failures, running.pool.Close(ctx))
	}
	e.continuations.Shutdown()
	failures = append(failures, e.inflight.MarkClean())
	return errors.Join(failures...)
}
