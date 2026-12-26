package export_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

func failWith(err error) route.ActionFunc {
	return func(
		invocation.Call,
		string,
	) (
		answer.ActionResult,
		error,
	) {
		return answer.ActionResult{}, err
	}
}

func describeError(failure *types.Error) string {
	if denied := failure.Denied(); denied != nil {
		return describeDenial(denied)
	}
	if conflict := failure.Conflict(); conflict != nil {
		return "conflict:" + strconv.FormatUint(*conflict, 10)
	}
	for kind, text := range map[string]*string{
		"unavailable": failure.Unavailable(),
		"invalid":     failure.Invalid(),
		"not-found":   failure.NotFound(),
		"failed":      failure.Failed(),
	} {
		if text != nil {
			return kind + ":" + *text
		}
	}
	return failure.String()
}

func describeDenial(denial *types.Denial) string {
	if refused := denial.Refused(); refused != nil {
		return "refused:" + *refused
	}
	return "needs-approval:" + *denial.NeedsApproval()
}

func TestErrorsMapToTheContract(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"invalid", problem.Invalid("bad"), "invalid:bad"},
		{"failed", problem.Failed("exit 1"), "failed:exit 1"},
		{"refused", problem.Refused("loop cap"), "refused:loop cap"},
		{"needs approval", problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}, "needs-approval:process:git"},
		{"work at risk", problem.WorkAtRisk("1 commit"), "refused:work-at-risk 1 commit"},
		{"unavailable", problem.Error{Kind: problem.KindUnavailable, Message: "busy"}, "unavailable:busy"},
		{"not found", problem.Error{Kind: problem.KindNotFound, Message: "gone"}, "not-found:gone"},
		{"conflict", problem.Error{Kind: problem.KindConflict, Revision: 7}, "conflict:7"},
		{"timeout", problem.Error{Kind: problem.KindTimeout}, "timeout"},
		{"cancelled", problem.Error{Kind: problem.KindCancelled}, "cancelled"},
		{"full", problem.Error{Kind: problem.KindFull}, "full"},
		{"plain", errors.New("boom"), "failed:boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bound(guest.Routes{Actions: map[string]route.ActionFunc{"git.x": failWith(tc.err)}})
			result := witguest.Exports.Action("git.x", types.Context{}, "{}")
			requireEqual(t, describeError(result.Err()), tc.want)
		})
	}
}

func TestUnknownActionIsInvalid(t *testing.T) {
	bound(guest.Routes{})
	result := witguest.Exports.Action("git.nothing", types.Context{}, "{}")
	requireEqual(t, describeError(result.Err()), "invalid:unknown action: git.nothing")
}
