package gitlab_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/gitlab"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	firstOne = "&per_page=100&page=1"
	onlyPage = "?per_page=100&page=1"
)

func forge(exec *double.Exec) port.Forge {
	return gitlab.New(rest.Client{Exec: exec, Site: fault.GitLab(), Cwd: "/repo", Host: "gitlab.com"}, "acme/app")
}

func signedIn() *double.Exec {
	exec := double.NewExec()
	exec.Ok("glab api --hostname gitlab.com user", `{"username":"me"}`)
	return exec
}

func writing(
	method string,
	path string,
) string {
	return "glab api --hostname gitlab.com " + path + " --method " + method + " --header Content-Type: application/json --input -"
}

func bodiesOf(exec *double.Exec) (written []string) {
	for _, call := range exec.Calls {
		if len(call.Stdin) > 0 {
			written = append(written, double.KeyOf(call)+" "+string(call.Stdin))
		}
	}
	return written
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
