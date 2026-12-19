package merge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/logger"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/script"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/save"
)

func TestServiceSurfacesGitFailures(t *testing.T) {
	failure := errors.New("process gone")
	git := script.New(script.Script{Failures: map[string]error{"add -- a.txt": failure}})
	service := merge.New(git, git, logger.New())
	err := service.Commit(save.CommitRequest{Dir: script.Dir, Chosen: []string{"a.txt"}, Subject: "s"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want it to wrap %v", err, failure)
	}
}
