package problem_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestErrorConstructors(t *testing.T) {
	cases := []struct {
		Name string
		got  problem.Error
		want problem.Error
	}{
		{"invalid", problem.Invalid("bad args"), problem.Error{Kind: problem.KindInvalid, Message: "bad args"}},
		{"failed", problem.Failed("exit 128"), problem.Error{Kind: problem.KindFailed, Message: "exit 128"}},
		{"refused", problem.Refused("path rule"), problem.Error{Kind: problem.KindRefused, Message: "path rule"}},
		{"conflict", problem.Conflict("workspace locked"), problem.Error{Kind: problem.KindConflict, Message: "workspace locked"}},
		{"needs approval", problem.NeedsApproval("process:git"), problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			rootfix.RequireEqual(t, tc.got, tc.want)
		})
	}
}

func TestErrorText(t *testing.T) {
	cases := []struct {
		Name string
		got  problem.Error
		want string
	}{
		{"failed", problem.Failed("exit 1"), "failed: exit 1"},
		{"needs approval", problem.NeedsApproval("net"), "needs-approval: net"},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			rootfix.RequireEqual(t, tc.got.Error(), tc.want)
		})
	}
}

func TestWorkAtRiskReasonStartsWithTheOpensWhenValue(t *testing.T) {
	cases := []struct {
		Name   string
		counts string
		want   problem.Error
	}{
		{"without counts", "", problem.Error{Kind: problem.KindRefused, Message: "work-at-risk"}},
		{"with counts", "2 commits, 1 file", problem.Error{Kind: problem.KindRefused, Message: "work-at-risk 2 commits, 1 file"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			got := problem.WorkAtRisk(tc.counts)
			rootfix.RequireEqual(t, got, tc.want)
			rootfix.RequireEqual(t, strings.HasPrefix(got.Message, problem.WorkAtRiskReason), true)
		})
	}
}

func TestAsError(t *testing.T) {
	cases := []struct {
		Name string
		err  error
		want problem.Error
	}{
		{"guest error", problem.Invalid("x"), problem.Invalid("x")},
		{"wrapped guest error", fmt.Errorf("op: %w", problem.NeedsApproval("net")), problem.NeedsApproval("net")},
		{"plain error", errors.New("boom"), problem.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			rootfix.RequireEqual(t, problem.AsError(tc.err), tc.want)
		})
	}
}
