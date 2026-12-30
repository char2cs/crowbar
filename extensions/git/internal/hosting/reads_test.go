package hosting_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const page = "&per_page=100&page=1"

func forgeReplies() *double.Exec {
	exec := double.NewExec()
	exec.Ok("gh api --hostname github.com user", `{"login":"me"}`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls?state=open&sort=created&direction=desc"+page, "[]")
	exec.Ok("gh api --hostname github.com repos/acme/api/issues?state=open&sort=created&direction=desc"+page, "[]")
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/comments?sort=created&direction=desc&per_page=100&page=1", "[]")
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/comments?sort=created&direction=desc&per_page=100&page=1", "[]")
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/1", `{"number":1,"title":"T","head":{"sha":"c"}}`)
	for _, path := range []string{"issues/1/comments", "pulls/1/comments", "pulls/1/files", "pulls/1/reviews"} {
		exec.Ok("gh api --hostname github.com repos/acme/api/"+path+"?per_page=100&page=1", "[]")
	}
	exec.Ok("gh api --hostname github.com graphql --method POST --header Content-Type: application/json --input -", "{}")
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
	empty := `[]`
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

func crowded() *double.Exec {
	exec := forgeReplies()
	full := "[" + strings.TrimSuffix(strings.Repeat(`{"number":1},`, 100), ",") + "]"
	for number := 1; number <= 11; number++ {
		exec.Ok("gh api --hostname github.com repos/acme/api/issues?state=open&sort=created&direction=desc&per_page=100&page="+strconv.Itoa(number), full)
	}
	return exec
}

func TestMoreThanAThousandItemsIsAnError(t *testing.T) {
	_, err := serve(crowded(), "list-issues", `{"repository":"acme/api"}`)
	var told problem.Error
	expect.Equal(t, errors.As(err, &told), true)
	expect.Equal(t, told.Message, "There are more than 1000. Narrow it by state or labels.")
}
