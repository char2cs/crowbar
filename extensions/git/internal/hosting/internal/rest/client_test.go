package rest_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

func TestSendPutsTheBodyOnStandardInput(t *testing.T) {
	exec := double.NewExec()
	exec.Ok("gh api repos/a/b/issues --method POST --header Content-Type: application/json --input -", `{"name":"made"}`)
	made := item{}
	err := client(exec).Send("POST", "repos/a/b/issues", item{Name: "--help"}, &made)
	expect.Equal(t, err, nil)
	expect.Equal(t, made.Name, "made")
	expect.Equal(t, string(exec.Calls[0].Stdin), `{"name":"--help"}`)
}

type failureCase struct {
	name    string
	stderr  string
	missing bool
	kind    problem.ErrorKind
	says    string
}

func (tc failureCase) run(t *testing.T) {
	exec := double.NewExec()
	exec.Exit("gh api user", tc.stderr)
	if tc.missing {
		exec.Missing("gh api user")
	}
	err := client(exec).Get("user", &item{})
	var told problem.Error
	expect.Equal(t, errors.As(err, &told), true)
	expect.Equal(t, told.Kind, tc.kind)
	expect.Equal(t, strings.Contains(told.Message, tc.says), true)
}

func TestAFailedCallSaysWhy(t *testing.T) {
	cases := []failureCase{
		{name: "signed out", stderr: "run gh auth login", kind: problem.KindUnavailable, says: "signed in"},
		{name: "no network", stderr: "error connecting to api.github.com", kind: problem.KindUnavailable, says: "network"},
		{name: "not installed", missing: true, kind: problem.KindUnavailable, says: "gh could not be run"},
		{name: "its own words", stderr: "gh: Validation Failed (HTTP 422)", kind: problem.KindFailed, says: "Validation Failed (HTTP 422)"},
		{name: "no words", kind: problem.KindFailed, says: "GitHub could not do this"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAPermissionThatIsMissingIsPassedOn(t *testing.T) {
	exec := double.NewExec()
	exec.Errs["gh api user"] = problem.Error{Kind: problem.KindNeedsApproval, Message: "process:gh"}
	err := client(exec).Get("user", &item{})
	expect.Equal(t, problem.AsError(err).Kind, problem.KindNeedsApproval)
}

func TestEveryCallNamesItsHost(t *testing.T) {
	exec := double.NewExec()
	exec.Ok("gh api --hostname github.com user", `{}`)
	named := client(exec)
	named.Host = "github.com"
	expect.Equal(t, named.Get("user", &item{}), nil)
}

func TestAWriteThatAnswersNothingIsNotAFailure(t *testing.T) {
	exec := double.NewExec()
	exec.Ok("gh api x --method DELETE --header Content-Type: application/json --input -", "")
	expect.Equal(t, client(exec).Send("DELETE", "x", item{}, &item{}), nil)
}
