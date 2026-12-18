package callhost

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const maxPendingMs = uint64(math.MaxInt64 / int64(time.Millisecond))

type Calls interface {
	Pending(
		_ context.Context,
		timeoutMs uint64,
		onTimeout runtime.ToolResult,
		topic string,
	) (
		result string,
		err error,
	)
	Complete(
		_ context.Context,
		waitID string,
		value runtime.ToolResult,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	List(
		_ context.Context,
		topic string,
	) (
		result []string,
		err error,
	)
	Fail(
		_ context.Context,
		waitID string,
		reason string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type calls struct {
	owner   domain.ExtensionID
	opener  Opener
	settler Settler
}

func New(
	owner domain.ExtensionID,
	opener Opener,
	settler Settler,
) Calls {
	return &calls{owner: owner, opener: opener, settler: settler}
}

func (c *calls) Pending(
	_ context.Context,
	timeoutMs uint64,
	onTimeout runtime.ToolResult,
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
	value runtime.ToolResult,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return outcome.Failed[runtime.Unit](fmt.Errorf("calls: encode value: %w", err)), nil
	}
	return outcome.SettledUnit(c.settler.Complete(c.owner, waitID, encoded)), nil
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
	result runtime.Result[runtime.Unit, runtime.Error],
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
