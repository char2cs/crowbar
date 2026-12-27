package gitport_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

func TestGitRunsStreamsAndFeedsARealGit(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write("new.txt", "n\n")
	git := gitport.Git{Exec: repo.Process()}

	fed, feedErr := git.Feed(repo.Dir(), []byte("new.txt\x00"), "update-index", "--add", "-z", "--stdin")
	var out strings.Builder
	streamed, streamErr := git.Stream(repo.Dir(), &out, "diff", "--cached", "--name-only")
	refused, runErr := git.Run(repo.Dir(), "no-such-command")

	if err := errors.Join(feedErr, streamErr, runErr); err != nil {
		t.Fatal(err)
	}
	if fed.ExitCode != 0 || refused.ExitCode == 0 {
		t.Fatalf("fed = %+v, refused = %+v", fed, refused)
	}
	if streamed.Stdout != "" || out.String() != "new.txt\n" {
		t.Fatalf("stream = %+v of %q", streamed, out.String())
	}
}
