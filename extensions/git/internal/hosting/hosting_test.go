package hosting_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

type finder map[string]locate.Repository

func (f finder) All(string) (
	all []locate.Repository,
	err error,
) {
	return nil, nil
}

func (f finder) Named(
	_ string,
	name string,
) (
	found locate.Repository,
	err error,
) {
	found, held := f[name]
	if !held {
		return found, problem.Invalid("unknown repository")
	}
	return found, nil
}

func repositories() finder {
	return finder{
		"acme/api":   {Root: "/api", Slug: "acme/api", Host: "github.com", Kind: kind.GitHub},
		"acme/web":   {Root: "/web", Slug: "acme/web", Host: "gitlab.com", Kind: kind.GitLab},
		"acme/local": {Root: "/local", Slug: "acme/local", Kind: kind.None},
	}
}

func serve(
	exec *double.Exec,
	function string,
	args string,
) (
	result string,
	err error,
) {
	service := hosting.New(hosting.Deps{Finder: repositories(), Exec: exec})
	handler := service.Serves()[slot.ServeKey{Interface: hosting.Interface, Function: function}]
	return handler(invocation.Call{SpaceID: "s1"}, args)
}

type refusedCase struct {
	name     string
	function string
	args     string
}

func (tc refusedCase) run(t *testing.T) {
	exec := double.NewExec()
	_, err := serve(exec, tc.function, tc.args)
	var told problem.Error
	expect.Equal(t, errors.As(err, &told), true)
	expect.Equal(t, told.Kind, problem.KindInvalid)
	expect.Equal(t, len(exec.Calls), 0)
}

func TestACallThatCannotBeMadeRunsNothing(t *testing.T) {
	cases := []refusedCase{
		{"not json", "list-issues", "{"},
		{"unknown repository", "list-issues", `{"repository":"x/y"}`},
		{"not on a forge", "list-issues", `{"repository":"acme/local"}`},
		{"a comment on nothing known", "post-comment", `{"repository":"acme/api","number":1,"text":"t","on":"thread"}`},
		{"no number", "get-pull-request", `{"repository":"acme/api"}`},
		{"no comment text", "post-comment", `{"repository":"acme/api","number":1}`},
		{"review without a commit", "post-review", `{"repository":"acme/api","number":1,"verdict":"approve"}`},
		{"remark without a line", "post-review", `{"repository":"acme/api","number":1,"commit":"c","verdict":"comment","remarks":[{"path":"a","text":"t"}]}`},
		{"issue without a title", "open-issue", `{"repository":"acme/api"}`},
		{"pull request without a branch", "open-pull-request", `{"repository":"acme/api","title":"t"}`},
		{"merge without a commit", "merge-pull-request", `{"repository":"acme/api","number":1}`},
		{"labels on nothing", "set-labels", `{"repository":"acme/api"}`},
		{"close nothing", "close-issue", `{"repository":"acme/api","number":-1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
