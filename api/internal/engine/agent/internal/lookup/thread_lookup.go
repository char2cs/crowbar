package lookup

import (
	"context"
	"fmt"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
	threadport "github.com/char2cs/crowbar/api/internal/engine/agent/port/thread"
)

type threadLookup struct {
	get func(
		ctx context.Context,
		threadID string,
	) (
		modelrecord.Record,
		error,
	)
}

func NewPresence(
	get func(
		ctx context.Context,
		threadID string,
	) (
		modelrecord.Record,
		error,
	),
) threadport.Presence {
	return threadLookup{get: get}
}

func NewDirs(
	get func(
		ctx context.Context,
		threadID string,
	) (
		modelrecord.Record,
		error,
	),
) threadport.Dirs {
	return threadLookup{get: get}
}

func (t threadLookup) Present(
	ctx context.Context,
	threadID string,
) (
	bool,
	error,
) {
	_, err := t.get(ctx, threadID)
	if admission.NotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("agent: look up thread %s: %w", threadID, err)
	}
	return true, nil
}

func (t threadLookup) Cwd(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	record, err := t.get(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("agent: look up thread %s: %w", threadID, err)
	}
	return record.Cwd, nil
}
