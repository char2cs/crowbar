package callhost_test

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/callhost"
)

func NewCalls(
	extension domain.ExtensionID,
	table *continuation.Table,
) callhost.Calls {
	return callhost.New(extension, table, table)
}

func NewTable() *continuation.Table {
	return continuation.New(&steppingContinuationClock{now: Epoch()})
}

type steppingContinuationClock struct{ now time.Time }

func (c *steppingContinuationClock) Now() time.Time { return c.now }

func (c *steppingContinuationClock) After(
	time.Duration,
) <-chan time.Time {
	return make(chan time.Time)
}

const Owner domain.ExtensionID = "git"

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}
