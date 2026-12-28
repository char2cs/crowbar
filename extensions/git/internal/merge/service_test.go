package merge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
	"github.com/char2cs/crowbar/extensions/git/tests/mergescript"
)

func TestServiceSurfacesGitFailures(t *testing.T) {
	failure := errors.New("process gone")
	git := mergescript.NewScript(mergescript.Script{Failures: map[string]error{"update-index --add --remove --replace -z --stdin": failure}})
	service := merge.New(git, git, mergescript.NewRecorder())
	err := service.Commit(save.CommitRequest{Dir: mergescript.Dir, Chosen: []string{"a.txt"}, Subject: "s"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want it to wrap %v", err, failure)
	}
}
