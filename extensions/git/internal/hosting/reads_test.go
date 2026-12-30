package hosting_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

const page = "&per_page=100&page=1"

func forgeReplies() *double.Exec {
	exec := double.NewExec()
	exec.Ok("gh api user", `{"login":"me"}`)
	exec.Ok("gh api repos/acme/api/pulls?state=open&sort=created&direction=desc"+page, "[]")
	exec.Ok("gh api repos/acme/api/issues?state=open&sort=created&direction=desc"+page, "[]")
	exec.Ok("gh api repos/acme/api/issues/comments?sort=created&direction=desc&per_page=100&page=1", "[]")
	exec.Ok("gh api repos/acme/api/pulls/comments?sort=created&direction=desc&per_page=100&page=1", "[]")
	exec.Ok("gh api repos/acme/api/pulls/1", `{"number":1,"title":"T","head":{"sha":"c"}}`)
	for _, path := range []string{"issues/1/comments", "pulls/1/comments", "pulls/1/files"} {
		exec.Ok("gh api repos/acme/api/"+path+"?per_page=100&page=1", "[]")
	}
	return exec
}

type readCase struct {
	name     string
	function string
	args     string
	want     string
}

func (tc readCase) run(t *testing.T) {
	result, err := serve(forgeReplies(), tc.function, tc.args)
	expect.Equal(t, err, nil)
	expect.Equal(t, result, tc.want)
}

func TestReadsAnswerJSON(t *testing.T) {
	empty := `{"items":[],"complete":true}`
	cases := []readCase{
		{"pull requests", "list-pull-requests", `{"repository":"acme/api"}`, empty},
		{"issues", "list-issues", `{"repository":"acme/api"}`, empty},
		{"comments", "list-comments", `{"repository":"acme/api"}`, empty},
		{
			"one pull request", "get-pull-request", `{"repository":"acme/api","number":1}`,
			`{"number":1,"title":"T","author":"","mine":false,"fork":true,"draft":false,"branch":"","labels":[],"commit":"c","url":"","text":"","comments":[],"files":[],"patch":"","complete":true}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
