package session_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

var errChain = errors.New("switch --detach: exit 128: fatal: no")

type explainingCase struct {
	name   string
	cause  error
	shown  string
	logged []string
}

func (tc explainingCase) run(t *testing.T) {
	var logged []string
	warn := func(message string) { logged = append(logged, message) }
	failing := func(
		invocation.Call,
		string,
	) (
		answer.ActionResult,
		error,
	) {
		return answer.ActionResult{}, tc.cause
	}
	explaining := session.Explaining(warn, map[string]route.ActionFunc{"git.detach": failing})
	_, err := explaining["git.detach"](invocation.Call{}, "")
	if !errors.Is(err, tc.cause) {
		t.Fatalf("cause lost in %v", err)
	}
	if got := shownText(err); got != tc.shown {
		t.Fatalf("shown = %q, want %q", got, tc.shown)
	}
	if !slices.Equal(logged, tc.logged) {
		t.Fatalf("logged = %v, want %v", logged, tc.logged)
	}
}

func shownText(err error) string {
	if err == nil {
		return ""
	}
	return problem.AsError(err).Message
}

func TestExplainingShowsAPlainTextAndLogsTheChain(t *testing.T) {
	cases := []explainingCase{
		{
			name:   "a chain",
			cause:  errChain,
			shown:  "Git could not finish this. Crowbar's log says why.",
			logged: []string{"git.detach: " + errChain.Error()},
		},
		{name: "a guest problem", cause: problem.Refused("locked"), shown: "locked"},
		{name: "nothing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
