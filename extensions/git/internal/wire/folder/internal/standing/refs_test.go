package standing_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/standing"
)

var errBoom = errors.New("boom")

type runner struct {
	result  cli.Result
	failure error
	args    [][]string
}

func (r *runner) Run(
	_ string,
	args ...string,
) (
	cli.Result,
	error,
) {
	r.args = append(r.args, args)
	return r.result, r.failure
}

func TestTipsAsksGitOnceForExactlyTheRefsGiven(t *testing.T) {
	git := &runner{result: cli.Result{Stdout: "a1 refs/heads/dev\nb2 refs/remotes/origin/dev\n"}}
	got, err := standing.NewRefs(git).Tips("/r", []string{"refs/heads/dev", "refs/remotes/origin/dev", "refs/heads/gone"})
	if want := map[string]string{"refs/heads/dev": "a1", "refs/remotes/origin/dev": "b2"}; err != nil || !maps.Equal(got, want) {
		t.Fatalf("tips = %v, %v", got, err)
	}
	want := []string{"for-each-ref", "--format=%(objectname) %(refname)", "refs/heads/dev", "refs/remotes/origin/dev", "refs/heads/gone"}
	if len(git.args) != 1 || !slices.Equal(git.args[0], want) {
		t.Fatalf("asked %v", git.args)
	}
}

func TestTipsOfNoRefsAsksNothing(t *testing.T) {
	git := &runner{}
	if got, err := standing.NewRefs(git).Tips("/r", nil); err != nil || len(got) != 0 {
		t.Fatalf("tips = %v, %v", got, err)
	}
	if len(git.args) != 0 {
		t.Fatalf("asked %v", git.args)
	}
}

func TestTipsReportsAGitThatFails(t *testing.T) {
	for _, git := range []*runner{{failure: errBoom}, {result: cli.Result{ExitCode: 128}}} {
		if _, err := standing.NewRefs(git).Tips("/r", []string{"refs/heads/dev"}); err == nil {
			t.Fatalf("%+v was accepted", git)
		}
	}
}
