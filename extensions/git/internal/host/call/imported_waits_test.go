package call_test

import (
	"errors"
	"reflect"
	"testing"
	"time"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	render "github.com/char2cs/crowbar/extensions/git/internal/review/render"

	"go.bytecodealliance.org/cm"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	call "github.com/char2cs/crowbar/extensions/git/internal/host/call"
	domaincall "github.com/char2cs/crowbar/extensions/git/tests/fake/call"
	domainclock "github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	domainfault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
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
	var fault domainfault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	if fault.Kind == domainfault.KindNotFound {
		return types.ErrorNotFound(fault.Message)
	}
	if fault.Kind == domainfault.KindUnavailable {
		return types.ErrorUnavailable(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func tableOf(source *domaincall.Fake) call.Imports {
	return call.Imports{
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
	source *domaincall.Fake,
	clock *domainclock.Clock,
	waits call.Waits,
) {
	clock = domainclock.New(time.Unix(0, 0))
	source = domaincall.NewCalls(domainfault.NewFaults(), clock)
	return source, clock, call.New(tableOf(source))
}

func TestPendingOpensAWaitListedUnderItsTopic(t *testing.T) {
	_, _, waits := newWaits()
	first, err := waits.Pending(1000, answer.ToolResult{Text: "timed out"}, "owner-a")
	requireEqual(t, err, nil)
	second, err := waits.Pending(1000, answer.ToolResult{}, "owner-b")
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
	onTimeout := answer.ToolResult{
		Text:    "still waiting",
		Images:  []answer.Image{{Name: "shot.png", Data: []byte{1, 2}}},
		IsError: true,
	}
	waitID, err := waits.Pending(500, onTimeout, "owner-a")
	requireEqual(t, err, nil)
	clock.Advance(time.Second)
	source.Expire()
	requireEqual(t, source.Completions(), []domaincall.Completion{{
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
	waitID, err := waits.Pending(1000, answer.ToolResult{}, "owner-a")
	requireEqual(t, err, nil)
	requireEqual(t, waits.Complete(waitID, render.ToolResult{Text: "unresolved comments"}), nil)
	requireEqual(t, len(waits.List("owner-a")), 0)
	requireEqual(t, source.Completions(), []domaincall.Completion{{
		WaitID: waitID,
		Result: turn.ToolResult{Text: "unresolved comments", Images: nil},
	}})
	var failure problem.Error
	err = waits.Complete(waitID, render.ToolResult{})
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, problem.KindNotFound)
}

func TestCompletePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		kind domainfault.ErrorKind
		want problem.ErrorKind
	}{
		{"unavailable", domainfault.KindUnavailable, problem.KindUnavailable},
		{"not found", domainfault.KindNotFound, problem.KindNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := domainfault.NewFaults()
			faults.Inject(domainfault.CallCallsComplete, domainfault.NewError(tc.kind, "fault"), 1)
			source := domaincall.NewCalls(faults, domainclock.New(time.Unix(0, 0)))
			waits := call.New(tableOf(source))
			waitID, err := waits.Pending(1000, answer.ToolResult{}, "owner-a")
			requireEqual(t, err, nil)
			var failure problem.Error
			err = waits.Complete(waitID, render.ToolResult{})
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Kind, tc.want)
		})
	}
}

func TestListReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	waits := call.New(call.Imports{
		Release: freed.release,
		List: func(string) cm.List[string] {
			return cm.ToList([]string{handed("w1"), handed("w2")})
		},
	})
	if got := waits.List("merge"); len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	freed.requireOnce(t, 3)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
