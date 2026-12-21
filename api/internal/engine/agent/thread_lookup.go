package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
)

type threadLookup struct {
	records *store.Store
}

func (t threadLookup) Present(
	ctx context.Context,
	threadID string,
) (
	bool,
	error,
) {
	_, err := t.records.Get(ctx, threadID)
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
	record, err := t.records.Get(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("agent: look up thread %s: %w", threadID, err)
	}
	return record.Cwd, nil
}
