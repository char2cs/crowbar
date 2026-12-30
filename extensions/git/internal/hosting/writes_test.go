package hosting_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/double"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

const write = " --header Content-Type: application/json --input -"

func writeReplies() *double.Exec {
	exec := double.NewExec()
	exec.Ok("gh api --hostname github.com user", `{"login":"me"}`)
	exec.Ok("gh api --hostname github.com repos/acme/api", `{"default_branch":"main"}`)
	exec.Ok("gh api --hostname github.com repos/acme/api/pulls/1", `{"number":1,"head":{"sha":"c"}}`)
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/1", `{"number":1}`)
	for _, key := range []string{
		"issues/1/comments --method POST", "pulls/1/reviews --method POST", "issues --method POST",
		"pulls --method POST", "pulls/1/merge --method PUT", "issues/1 --method PATCH",
	} {
		exec.Ok("gh api --hostname github.com repos/acme/api/"+key+write, `{"number":1,"id":2}`)
	}
	exec.Ok("gh api --hostname github.com repos/acme/api/issues/1/labels --method PUT"+write, `[]`)
	return exec
}

type writeCase struct {
	name     string
	function string
	args     string
	want     string
}

func (tc writeCase) run(t *testing.T) {
	result, err := serve(writeReplies(), tc.function, tc.args)
	expect.Equal(t, err, nil)
	expect.Equal(t, result, tc.want)
}

func TestWritesAnswerWhatWasMade(t *testing.T) {
	cases := []writeCase{
		{"comment", "post-comment", `{"repository":"acme/api","number":1,"text":"hi"}`, `{"id":"c2","number":1,"on":"issue","author":"","mine":true,"text":"hi","url":""}`},
		{"review", "post-review", `{"repository":"acme/api","number":1,"commit":"c","verdict":"approve"}`, `{"number":1,"commit":"c","verdict":"approve"}`},
		{"issue", "open-issue", `{"repository":"acme/api","title":"t"}`, `{"number":1}`},
		{"pull request", "open-pull-request", `{"repository":"acme/api","title":"t","branch":"b"}`, `{"number":1}`},
		{"merge", "merge-pull-request", `{"repository":"acme/api","number":1,"commit":"c"}`, `{"number":1}`},
		{"labels", "set-labels", `{"repository":"acme/api","number":1,"labels":["a"]}`, `{"number":1,"labels":["a"]}`},
		{"close", "close-issue", `{"repository":"acme/api","number":1}`, `{"number":1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
