package callhost

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witcalls "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/calls"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const maxPendingMs = uint64(math.MaxInt64 / int64(time.Millisecond))

type calls struct {
	owner   extension.ID
	opener  CallsOpener
	settler CallsSettler
}

func NewCalls(
	owner extension.ID,
	opener CallsOpener,
	settler CallsSettler,
) witcalls.Host {
	return &calls{owner: owner, opener: opener, settler: settler}
}

func (c *calls) Pending(
	_ context.Context,
	timeoutMs uint64,
	onTimeout wittypes.ToolResult,
	topic string,
) (
	result string,
	err error,
) {
	encoded, err := json.Marshal(onTimeout)
	if err != nil {
		return "", fmt.Errorf("calls: encode on-timeout: %w", err)
	}
	timeout := pendingTimeout(timeoutMs)
	return c.opener.Pending(c.owner, timeout, encoded, topic), nil
}

func (c *calls) Complete(
	_ context.Context,
	waitID string,
	value wittypes.ToolResult,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return witresult.Failed[witabi.Unit](fmt.Errorf("calls: encode value: %w", err)), nil
	}
	return witresult.SettledUnit(c.settler.Complete(c.owner, waitID, encoded)), nil
}

func (c *calls) List(
	_ context.Context,
	topic string,
) (
	result []string,
	err error,
) {
	return c.opener.List(c.owner, topic), nil
}

func (c *calls) Fail(
	_ context.Context,
	waitID string,
	reason string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(c.settler.Fail(c.owner, waitID, reason)), nil
}

func pendingTimeout(
	timeoutMs uint64,
) time.Duration {
	if timeoutMs > maxPendingMs {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(timeoutMs) * time.Millisecond
}
