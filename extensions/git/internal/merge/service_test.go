package merge_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

func TestServiceSurfacesGitFailures(t *testing.T) {
	failure := errors.New("process gone")
	git := rootfix.NewScriptedGit(rootfix.Script{Failures: map[string]error{"add -- a.txt": failure}})
	service := merge.New(git, git, &rootfix.RecordingLogger{})
	err := service.Commit(save.CommitRequest{Dir: rootfix.ScriptDir, Chosen: []string{"a.txt"}, Subject: "s"})
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want it to wrap %v", err, failure)
	}
}
