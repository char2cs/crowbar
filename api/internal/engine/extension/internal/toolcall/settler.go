package toolcall

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	replay "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	maxWait           = time.Duration(math.MaxInt64)
	unexpectedTool    = "guest returned an unexpected tool outcome"
	decodeWaitError   = "extension: decode awaited result: %w"
	encodeResultError = "extension: encode tool result: %w"
	readWaitError     = "extension: tool wait of agent %s: %w"
)

type settler struct {
	replays replay.Store
	waits   *continuation.Table
	limits  port.ToolLimits
}

func (s *settler) Call(
	ctx context.Context,
	key idempotency.Key,
	provider string,
	ask Ask,
) (
	result wittypes.ToolResult,
	err error,
) {
	run := func(
		ctx context.Context,
	) (
		wittypes.ToolResult,
		error,
	) {
		outcome, err := ask(ctx)
		if err != nil {
			return wittypes.ToolResult{}, err
		}
		return s.settle(ctx, outcome, provider)
	}
	if key == "" {
		return run(ctx)
	}
	return s.once(ctx, key, run)
}

func (s *settler) once(
	ctx context.Context,
	key idempotency.Key,
	run func(ctx context.Context) (wittypes.ToolResult, error),
) (
	result wittypes.ToolResult,
	err error,
) {
	kept, err := s.replays.Call(ctx, key, func(
		ctx context.Context,
	) (
		[]byte,
		error,
	) {
		ran, err := run(ctx)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(ran)
		if err != nil {
			return nil, fmt.Errorf(encodeResultError, err)
		}
		return encoded, nil
	})
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(kept, &result); err != nil {
		return result, fmt.Errorf(decodeWaitError, err)
	}
	return result, nil
}

func (s *settler) settle(
	ctx context.Context,
	outcome wittypes.ToolOutcome,
	provider string,
) (
	result wittypes.ToolResult,
	err error,
) {
	switch settled := outcome.(type) {
	case wittypes.ToolOutcomeDone:
		return settled.Value, nil
	case wittypes.ToolOutcomePending:
		limit, err := s.wait(ctx, provider)
		if err != nil {
			return result, err
		}
		return s.await(ctx, settled.Value, limit)
	}
	return result, fault.Failed{Reason: unexpectedTool}
}

func (s *settler) wait(
	ctx context.Context,
	provider string,
) (
	limit time.Duration,
	err error,
) {
	limits, err := s.limits.List(ctx)
	if err != nil {
		return 0, fmt.Errorf(readWaitError, provider, err)
	}
	for _, held := range limits {
		if held.ProviderID == provider && held.Wait > 0 {
			return held.Wait, nil
		}
	}
	return maxWait, nil
}

func (s *settler) await(
	ctx context.Context,
	waitID string,
	limit time.Duration,
) (
	result wittypes.ToolResult,
	err error,
) {
	encoded, err := s.waits.Waiter.Await(ctx, waitID, limit)
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal(encoded, &result); err != nil {
		return result, fmt.Errorf(decodeWaitError, err)
	}
	return result, nil
}
