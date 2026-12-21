package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const maxPendingMs = uint64(math.MaxInt64 / int64(time.Millisecond))

type Calls struct {
	owner   extension.ID
	opener  callhost.CallsOpener
	settler callhost.CallsSettler
}

func NewCalls(
	owner extension.ID,
	opener callhost.CallsOpener,
	settler callhost.CallsSettler,
) *Calls {
	return &Calls{owner: owner, opener: opener, settler: settler}
}

func (c *Calls) Pending(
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

func (c *Calls) Complete(
	_ context.Context,
	waitID string,
	value wittypes.ToolResult,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return outcome.Failed[witabi.Unit](fmt.Errorf("calls: encode value: %w", err)), nil
	}
	return outcome.SettledUnit(c.settler.Complete(c.owner, waitID, encoded)), nil
}

func (c *Calls) List(
	_ context.Context,
	topic string,
) (
	result []string,
	err error,
) {
	return c.opener.List(c.owner, topic), nil
}

func (c *Calls) Fail(
	_ context.Context,
	waitID string,
	reason string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return outcome.SettledUnit(c.settler.Fail(c.owner, waitID, reason)), nil
}

func pendingTimeout(
	timeoutMs uint64,
) time.Duration {
	if timeoutMs > maxPendingMs {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(timeoutMs) * time.Millisecond
}
