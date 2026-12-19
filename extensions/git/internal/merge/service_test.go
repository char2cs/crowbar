package merge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/save"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/testutil"
)

func TestServiceSurfacesGitFailures(t *testing.T) {
	failure := errors.New("process gone")
	git := testutil.NewScriptedGit(testutil.Script{Failures: map[string]error{"add -- a.txt": failure}})
	service := merge.New(git, git, &testutil.RecordingLogger{})
	err := service.Commit(save.CommitRequest{Dir: testutil.ScriptDir, Chosen: []string{"a.txt"}, Subject: "s"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want it to wrap %v", err, failure)
	}
}
