package host_test

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

func TestErrorMapsEveryHostFailureToAGuestError(t *testing.T) {
	cases := []failureCase{
		{"refused", types.ErrorDenied(types.DenialRefused("no")), problem.Error{Kind: problem.KindRefused, Message: "no"}},
		{"needs approval", types.ErrorDenied(types.DenialNeedsApproval("fs")), problem.Error{Kind: problem.KindNeedsApproval, Message: "fs"}},
		{"unavailable", types.ErrorUnavailable("down"), problem.Error{Kind: problem.KindUnavailable, Message: "down"}},
		{"invalid", types.ErrorInvalid("bad"), problem.Error{Kind: problem.KindInvalid, Message: "bad"}},
		{"not found", types.ErrorNotFound("gone"), problem.Error{Kind: problem.KindNotFound, Message: "gone"}},
		{"failed", types.ErrorFailed("exit"), problem.Error{Kind: problem.KindFailed, Message: "exit"}},
		{"conflict", types.ErrorConflict(3), problem.Error{Kind: problem.KindConflict, Revision: 3}},
		{"timeout", types.ErrorTimeout(), problem.Error{Kind: problem.KindTimeout}},
		{"cancelled", types.ErrorCancelled(), problem.Error{Kind: problem.KindCancelled}},
		{"full", types.ErrorFull(), problem.Error{Kind: problem.KindFull}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

type failureCase struct {
	name    string
	failure types.Error
	want    problem.Error
}

func (tc failureCase) check(t *testing.T) {
	var got problem.Error
	if !errors.As(host.Error(handover.Free, tc.failure), &got) || got != tc.want {
		t.Fatalf("error = %+v, want %+v", got, tc.want)
	}
}

func TestUnitReturnsNilOnSuccessAndTheMappedFailureOtherwise(t *testing.T) {
	if err := host.Unit(handover.Free, cm.OK[cm.Result[types.Error, struct{}, types.Error]](struct{}{})); err != nil {
		t.Fatalf("success = %v", err)
	}
	failed := host.Unit(handover.Free, cm.Err[cm.Result[types.Error, struct{}, types.Error]](types.ErrorFull()))
	var got problem.Error
	if !errors.As(failed, &got) || got.Kind != problem.KindFull {
		t.Fatalf("failure = %v", failed)
	}
}

func TestErrorReleasesTheHostTextOnce(t *testing.T) {
	cases := []types.Error{
		types.ErrorUnavailable(handed("down")),
		types.ErrorInvalid(handed("bad")),
		types.ErrorNotFound(handed("gone")),
		types.ErrorFailed(handed("broke")),
		types.ErrorDenied(types.DenialRefused(handed("no"))),
		types.ErrorDenied(types.DenialNeedsApproval(handed("ask"))),
	}
	for _, failure := range cases {
		freed := released{}
		if err := host.Error(freed.release, failure); err == nil {
			t.Fatalf("%s: no error", failure.String())
		}
		freed.requireOnce(t, 1)
	}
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
