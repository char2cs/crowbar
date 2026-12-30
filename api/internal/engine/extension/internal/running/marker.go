package running

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
)

const inflightFailure = "extension: in-flight marker of %s: %w"

type marker struct {
	ports Ports
}

func (m *marker) Standard(
	ctx context.Context,
	id extension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return m.marked(ctx, id, m.ports.Containment.Runner.Run, invoke)
}

func (m *marker) Pulled(
	ctx context.Context,
	id extension.ID,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	return m.marked(ctx, id, m.ports.Containment.Runner.RunPulled, invoke)
}

func (m *marker) Job(
	name string,
) host.Runner {
	run := m.ports.Containment.Runner.Job(name)
	return func(
		ctx context.Context,
		id extension.ID,
		invoke func(ctx context.Context) ([]any, error),
	) (
		results []any,
		err error,
	) {
		return m.marked(ctx, id, run, invoke)
	}
}

func (m *marker) marked(
	ctx context.Context,
	id extension.ID,
	run host.Runner,
	invoke func(ctx context.Context) ([]any, error),
) (
	results []any,
	err error,
) {
	if err = m.ports.Inflight.Enter(id); err != nil {
		return nil, fmt.Errorf(inflightFailure, id, err)
	}
	results, err = run(ctx, id, invoke)
	return results, errors.Join(err, m.leave(id))
}

func (m *marker) leave(
	id extension.ID,
) error {
	if err := m.ports.Inflight.Leave(id); err != nil {
		return fmt.Errorf(inflightFailure, id, err)
	}
	return nil
}
