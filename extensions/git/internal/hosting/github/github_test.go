package github_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/github"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	viewer   = `{"login":"me"}`
	sent     = " --method %s --header Content-Type: application/json --input -"
	firstOne = "&per_page=100&page=1"
	onlyPage = "?per_page=100&page=1"
)

func forge(exec *double.Exec) port.Forge {
	return github.New(rest.Client{Exec: exec, Site: fault.GitHub(), Cwd: "/repo", Host: "github.com"}, "acme/api")
}

func signedIn() *double.Exec {
	exec := double.NewExec()
	exec.Ok("gh api --hostname github.com user", viewer)
	return exec
}

func writing(
	method string,
	path string,
) string {
	return "gh api --hostname github.com " + path + strings.Replace(sent, "%s", method, 1)
}

func bodyOf(
	exec *double.Exec,
	key string,
) string {
	for _, call := range exec.Calls {
		if double.KeyOf(call) == key {
			return string(call.Stdin)
		}
	}
	return ""
}

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	var told problem.Error
	expect.Equal(t, errors.As(err, &told), true)
	expect.Equal(t, told.Kind, want)
}
