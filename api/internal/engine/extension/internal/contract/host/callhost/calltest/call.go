package calltest

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/callhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
)

func NewCalls(
	extension domain.ExtensionID,
	table *continuation.Table,
) callhost.Calls {
	return callhost.New(extension, table, table)
}

func NewTable() *continuation.Table {
	return continuation.New(&steppingContinuationClock{now: scopetest.Epoch()})
}

type steppingContinuationClock struct{ now time.Time }

func (c *steppingContinuationClock) Now() time.Time { return c.now }

func (c *steppingContinuationClock) After(
	time.Duration,
) <-chan time.Time {
	return make(chan time.Time)
}
