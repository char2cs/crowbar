package merge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

func TestServiceSurfacesGitFailures(t *testing.T) {
	failure := errors.New("process gone")
	git := NewScript(Script{Failures: map[string]error{"add -- a.txt": failure}})
	service := merge.New(git, git, NewRecorder())
	err := service.Commit(save.CommitRequest{Dir: Dir, Chosen: []string{"a.txt"}, Subject: "s"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want it to wrap %v", err, failure)
	}
}
