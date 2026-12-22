package thread

import (
	"context"
	"fmt"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type reading struct {
	thread interface {
		Get(ctx context.Context, id string) (record.Record, error)
		State(ctx context.Context, id string) (string, error)
	}
	records interface {
		Get(ctx context.Context, id string) (record.Record, error)
		ListBySpace(ctx context.Context, spaceID string) ([]record.Record, error)
		Deleted(ctx context.Context, id string) (bool, error)
	}
	running interface {
		Is(threadID string) bool
	}
	offset threadport.Offset
}

func (r reading) Get(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return r.thread.Get(ctx, id)
}

func (r reading) List(
	ctx context.Context,
	spaceID string,
) (
	[]record.Record,
	error,
) {
	return r.records.ListBySpace(ctx, spaceID)
}

func (r reading) Snapshot(
	ctx context.Context,
	space string,
) (
	threads []record.Record,
	offset int64,
	err error,
) {
	offset, err = r.offset.Offset(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("agent: snapshot of %s: offset: %w", space, err)
	}
	threads, err = r.records.ListBySpace(ctx, space)
	if err != nil {
		return nil, 0, fmt.Errorf("agent: snapshot of %s: %w", space, err)
	}
	return threads, offset, nil
}

func (r reading) State(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	return r.thread.State(ctx, id)
}

func (r reading) Deleted(
	ctx context.Context,
	id string,
) (
	bool,
	error,
) {
	return r.records.Deleted(ctx, id)
}

func (r reading) IsWorking(
	id domainthread.ID,
) bool {
	return r.running.Is(id.String())
}

func (r reading) Cwd(
	ctx context.Context,
	id string,
) (
	string,
	error,
) {
	return lookup.NewDirs(r.records.Get).Cwd(ctx, id)
}
