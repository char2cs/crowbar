package problem_test

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type explained struct{}

func (explained) Error() string { return "op: exit 128: fatal: no" }

func (explained) Explain() string { return "no" }

func TestReadableNeverShowsAChain(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"explains itself", fmt.Errorf("a: b: %w", explained{}), "no"},
		{"guest message", fmt.Errorf("a: b: %w", problem.Failed("disk full")), "disk full"},
		{"a timeout", problem.Error{Kind: problem.KindTimeout}, "Git took too long to answer."},
		{"a bare refusal", problem.Error{Kind: problem.KindCancelled}, "Git could not finish this. Crowbar's log says why."},
		{"anything else", errors.New("a: b: c"), "Git could not finish this. Crowbar's log says why."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, problem.Readable(tc.err), tc.want)
		})
	}
}

func TestGitSentenceIsWhatGitSaid(t *testing.T) {
	cases := map[string]string{
		"Preparing worktree\nfatal: 'x' is locked": "'x' is locked",
		"error: pathspec did not match":            "pathspec did not match",
		"conflict in a.txt\nmore":                  "conflict in a.txt",
		"":                                         "Git could not finish this. Crowbar's log says why.",
	}
	for output, want := range cases {
		requireEqual(t, problem.GitSentence(output), want)
	}
}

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
		{"needs approval", problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}, problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEqual(t, tc.got, tc.want)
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
		{"needs approval", problem.Error{Kind: problem.KindNeedsApproval, Message: "net"}, "needs-approval: net"},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEqual(t, tc.got.Error(), tc.want)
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
			requireEqual(t, got, tc.want)
			requireEqual(t, strings.HasPrefix(got.Message, problem.WorkAtRiskReason), true)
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
		{"wrapped guest error", fmt.Errorf("op: %w", problem.Error{Kind: problem.KindNeedsApproval, Message: "net"}), problem.Error{Kind: problem.KindNeedsApproval, Message: "net"}},
		{"plain error", errors.New("boom"), problem.Failed("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEqual(t, problem.AsError(tc.err), tc.want)
		})
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestIsMissingKnowsBothNotFoundForms(t *testing.T) {
	missing := []error{
		fmt.Errorf("stat: %w", fs.ErrNotExist),
		fmt.Errorf("stat: %w", problem.Error{Kind: problem.KindNotFound}),
	}
	for _, err := range missing {
		if !problem.IsMissing(err) {
			t.Fatalf("IsMissing(%v) = false", err)
		}
	}
	if problem.IsMissing(errors.New("denied")) {
		t.Fatal("IsMissing(denied) = true")
	}
}
