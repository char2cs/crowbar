package call_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakecall "github.com/char2cs/crowbar/extensions/git/internal/fake/call"
	fakeclock "github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	call "github.com/char2cs/crowbar/extensions/git/internal/host/call"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"go.bytecodealliance.org/cm"
)

type completeResult = cm.Result[witcalls.Error, struct{}, witcalls.Error]

func decodeResult(value witcalls.ToolResult) (decoded turn.ToolResult) {
	decoded = turn.ToolResult{Text: value.Text, IsError: value.IsError}
	for _, image := range value.Images.Slice() {
		decoded.Images = append(decoded.Images, turn.ToolImage{Name: image.F0, Data: image.F1.Slice()})
	}
	return decoded
}

func encodeFault(err error) types.Error {
	var fault fakefault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fakefault.KindNotFound:
		return types.ErrorNotFound(fault.Message)
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func tableOf(source *fakecall.Calls) call.Imports {
	return call.Imports{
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
		) completeResult {
			err := source.Complete(waitID, decodeResult(value))
			if err != nil {
				return cm.Err[completeResult](encodeFault(err))
			}
			return cm.OK[completeResult](struct{}{})
		},
		List: func(topic string) cm.List[string] {
			return cm.ToList(source.List(topic))
		},
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func newWaits() (
	source *fakecall.Calls,
	clock *fakeclock.Clock,
	waits call.Waits,
) {
	clock = fakeclock.NewClock(time.Unix(0, 0))
	source = fakecall.NewCalls(fakefault.NewFaults(), clock)
	return source, clock, call.New(tableOf(source))
}

func TestPendingOpensAWaitListedUnderItsTopic(t *testing.T) {
	_, _, waits := newWaits()
	first, err := waits.Pending(1000, guest.ToolResult{Text: "timed out"}, "owner-a")
	requireEqual(t, err, nil)
	second, err := waits.Pending(1000, guest.ToolResult{}, "owner-b")
	requireEqual(t, err, nil)
	cases := []struct {
		name  string
		topic string
		want  []string
	}{
		{"first owner", "owner-a", []string{first}},
		{"second owner", "owner-b", []string{second}},
		{"unknown owner", "owner-c", []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, append([]string{}, waits.List(tc.topic)...), tc.want)
		})
	}
}

func TestPendingCarriesTheTimeoutResultIncludingImages(t *testing.T) {
	source, clock, waits := newWaits()
	onTimeout := guest.ToolResult{
		Text:    "still waiting",
		Images:  []guest.Image{{Name: "shot.png", Data: []byte{1, 2}}},
		IsError: true,
	}
	waitID, err := waits.Pending(500, onTimeout, "owner-a")
	requireEqual(t, err, nil)
	clock.Advance(time.Second)
	source.Expire()
	requireEqual(t, source.Completions(), []fakecall.Completion{{
		WaitID: waitID,
		Result: turn.ToolResult{
			Text:    "still waiting",
			Images:  []turn.ToolImage{{Name: "shot.png", Data: []byte{1, 2}}},
			IsError: true,
		},
		TimedOut: true,
	}})
}

func TestCompleteSettlesTheWaitOnce(t *testing.T) {
	source, _, waits := newWaits()
	waitID, err := waits.Pending(1000, guest.ToolResult{}, "owner-a")
	requireEqual(t, err, nil)
	requireEqual(t, waits.Complete(waitID, review.ToolResult{Text: "unresolved comments"}), nil)
	requireEqual(t, len(waits.List("owner-a")), 0)
	requireEqual(t, source.Completions(), []fakecall.Completion{{
		WaitID: waitID,
		Result: turn.ToolResult{Text: "unresolved comments", Images: nil},
	}})
	var failure guest.Error
	err = waits.Complete(waitID, review.ToolResult{})
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, guest.KindNotFound)
}

func TestCompletePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		kind fakefault.ErrorKind
		want guest.ErrorKind
	}{
		{"unavailable", fakefault.KindUnavailable, guest.KindUnavailable},
		{"not found", fakefault.KindNotFound, guest.KindNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fakefault.NewFaults()
			faults.Inject(fakefault.CallCallsComplete, fakefault.NewError(tc.kind, "fault"), 1)
			source := fakecall.NewCalls(faults, fakeclock.NewClock(time.Unix(0, 0)))
			waits := call.New(tableOf(source))
			waitID, err := waits.Pending(1000, guest.ToolResult{}, "owner-a")
			requireEqual(t, err, nil)
			var failure guest.Error
			err = waits.Complete(waitID, review.ToolResult{})
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}
