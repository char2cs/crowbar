package call

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
)

const (
	waitIDPrefix = "wait-"
	missingWait  = "no open wait "
)

type Calls struct {
	faults      *fault.Faults
	clock       *clock.Clock
	waits       map[string]pendingWait
	completions []Completion
	issued      int
}

func NewCalls(
	faults *fault.Faults,
	clock *clock.Clock,
) *Calls {
	return &Calls{faults: faults, clock: clock, waits: map[string]pendingWait{}}
}

func (c *Calls) Pending(
	timeoutMs uint64,
	onTimeout turn.ToolResult,
	topic string,
) (waitID string) {
	c.issued++
	waitID = fmt.Sprintf("%s%d", waitIDPrefix, c.issued)
	deadline := c.clock.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
	c.waits[waitID] = pendingWait{topic: topic, deadline: deadline, onTimeout: onTimeout}
	return waitID
}

func (c *Calls) List(topic string) []string {
	open := slices.DeleteFunc(slices.Collect(maps.Keys(c.waits)), func(waitID string) bool {
		return c.waits[waitID].topic != topic
	})
	slices.SortFunc(open, compareWaitIDs)
	return open
}

func (c *Calls) Complete(
	waitID string,
	value turn.ToolResult,
) error {
	if err := c.faults.Trip(fault.CallCallsComplete); err != nil {
		return err
	}
	return c.settle(waitID, Completion{WaitID: waitID, Result: value})
}

func (c *Calls) Fail(
	waitID string,
	reason string,
) error {
	if err := c.faults.Trip(fault.CallCallsFail); err != nil {
		return err
	}
	return c.settle(waitID, Completion{WaitID: waitID, Failure: reason})
}

func (c *Calls) Expire() {
	now := c.clock.Now()
	for _, waitID := range slices.SortedFunc(maps.Keys(c.waits), compareWaitIDs) {
		wait := c.waits[waitID]
		if !wait.deadline.After(now) {
			delete(c.waits, waitID)
			c.completions = append(c.completions, Completion{WaitID: waitID, Result: wait.onTimeout, TimedOut: true})
		}
	}
}

func (c *Calls) Completions() []Completion {
	return slices.Clone(c.completions)
}

func (c *Calls) settle(
	waitID string,
	completion Completion,
) error {
	if _, open := c.waits[waitID]; !open {
		return fault.NewError(fault.KindNotFound, missingWait+waitID)
	}
	delete(c.waits, waitID)
	c.completions = append(c.completions, completion)
	return nil
}

func compareWaitIDs(
	left string,
	right string,
) int {
	if len(left) != len(right) {
		return len(left) - len(right)
	}
	return strings.Compare(left, right)
}
