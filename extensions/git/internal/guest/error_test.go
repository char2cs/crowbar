package guest_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestErrorConstructors(t *testing.T) {
	cases := []struct {
		name string
		got  guest.Error
		want guest.Error
	}{
		{"invalid", guest.Invalid("bad args"), guest.Error{Kind: guest.KindInvalid, Message: "bad args"}},
		{"failed", guest.Failed("exit 128"), guest.Error{Kind: guest.KindFailed, Message: "exit 128"}},
		{"refused", guest.Refused("path rule"), guest.Error{Kind: guest.KindRefused, Message: "path rule"}},
		{"conflict", guest.Conflict("workspace locked"), guest.Error{Kind: guest.KindConflict, Message: "workspace locked"}},
		{"needs approval", guest.NeedsApproval("process:git"), guest.Error{Kind: guest.KindNeedsApproval, Message: "process:git"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tc.got, tc.want)
		})
	}
}

func TestErrorText(t *testing.T) {
	cases := []struct {
		name string
		got  guest.Error
		want string
	}{
		{"failed", guest.Failed("exit 1"), "failed: exit 1"},
		{"needs approval", guest.NeedsApproval("net"), "needs-approval: net"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tc.got.Error(), tc.want)
		})
	}
}

func TestWorkAtRiskReasonStartsWithTheOpensWhenValue(t *testing.T) {
	cases := []struct {
		name   string
		counts string
		want   guest.Error
	}{
		{"without counts", "", guest.Error{Kind: guest.KindRefused, Message: "work-at-risk"}},
		{"with counts", "2 commits, 1 file", guest.Error{Kind: guest.KindRefused, Message: "work-at-risk 2 commits, 1 file"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := guest.WorkAtRisk(tc.counts)
			requireEqual(t, got, tc.want)
			requireEqual(t, strings.HasPrefix(got.Message, guest.WorkAtRiskReason), true)
		})
	}
}

func TestAsError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want guest.Error
	}{
		{"guest error", guest.Invalid("x"), guest.Invalid("x")},
		{"wrapped guest error", fmt.Errorf("op: %w", guest.NeedsApproval("net")), guest.NeedsApproval("net")},
		{"plain error", errors.New("boom"), guest.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, guest.AsError(tc.err), tc.want)
		})
	}
}
