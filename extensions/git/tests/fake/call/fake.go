package call

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostcall "github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

const (
	waitIDPrefix = "wait-"
	missingWait  = "no open wait "
)

type Fake struct {
	faults      *fault.Fake
	clock       *clock.Clock
	waits       map[string]pendingWait
	completions []Completion
	issued      int
}

func NewCalls(
	faults *fault.Fake,
	timeSource *clock.Clock,
) *Fake {
	return &Fake{faults: faults, clock: timeSource, waits: map[string]pendingWait{}}
}

func (c *Fake) Pending(
	timeoutMs uint64,
	onTimeout turn.ToolResult,
	topic string,
) (waitID string) {
	c.issued++
	waitID = fmt.Sprintf("%s%d", waitIDPrefix, c.issued)
	deadline := c.clock.Now().Add(time.Duration(min(timeoutMs, math.MaxInt64)) * time.Millisecond)
	c.waits[waitID] = pendingWait{topic: topic, deadline: deadline, onTimeout: onTimeout}
	return waitID
}

func (c *Fake) List(topic string) []string {
	open := slices.DeleteFunc(slices.Collect(maps.Keys(c.waits)), func(waitID string) bool {
		return c.waits[waitID].topic != topic
	})
	slices.SortFunc(open, compareWaitIDs)
	return open
}

func (c *Fake) Complete(
	waitID string,
	value turn.ToolResult,
) error {
	if err := c.faults.Trip(fault.CallCallsComplete); err != nil {
		return err
	}
	return c.settle(waitID, Completion{WaitID: waitID, Result: value})
}

func (c *Fake) Fail(
	waitID string,
	reason string,
) error {
	if err := c.faults.Trip(fault.CallCallsFail); err != nil {
		return err
	}
	return c.settle(waitID, Completion{WaitID: waitID, Failure: reason})
}

func (c *Fake) Expire() {
	now := c.clock.Now()
	for _, waitID := range slices.SortedFunc(maps.Keys(c.waits), compareWaitIDs) {
		wait := c.waits[waitID]
		if !wait.deadline.After(now) {
			delete(c.waits, waitID)
			c.completions = append(c.completions, Completion{WaitID: waitID, Result: wait.onTimeout, TimedOut: true})
		}
	}
}

func (c *Fake) Completions() []Completion {
	return slices.Clone(c.completions)
}

func (c *Fake) settle(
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

func decodeResult(value witcalls.ToolResult) (decoded turn.ToolResult) {
	decoded = turn.ToolResult{Text: value.Text, IsError: value.IsError}
	for _, image := range value.Images.Slice() {
		decoded.Images = append(decoded.Images, turn.ToolImage{Name: image.F0, Data: image.F1.Slice()})
	}
	return decoded
}

func encodeFault(err error) types.Error {
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	if failure.Kind == fault.KindNotFound {
		return types.ErrorNotFound(failure.Message)
	}
	if failure.Kind == fault.KindUnavailable {
		return types.ErrorUnavailable(failure.Message)
	}
	return types.ErrorFailed(failure.Message)
}

func Table(source *Fake) hostcall.Imports {
	return hostcall.Imports{
		Release: handover.Free,
		Pending: func(
			timeoutMs uint64,
			onTimeout witcalls.ToolResult,
			topic string,
		) string {
			return source.Pending(timeoutMs, decodeResult(onTimeout), topic)
		},
		Complete: func(
			waitID string,
			value witcalls.ToolResult,
		) cm.Result[witcalls.Error, struct{}, witcalls.Error] {
			err := source.Complete(waitID, decodeResult(value))
			if err != nil {
				return cm.Err[cm.Result[witcalls.Error, struct{}, witcalls.Error]](encodeFault(err))
			}
			return cm.OK[cm.Result[witcalls.Error, struct{}, witcalls.Error]](struct{}{})
		},
		List: func(topic string) cm.List[string] {
			return cm.ToList(source.List(topic))
		},
	}
}
