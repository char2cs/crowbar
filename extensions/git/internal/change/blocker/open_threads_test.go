package blocker_test

import (
	"testing"

	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"

	"github.com/char2cs/crowbar/extensions/git/internal/change/blocker"
)

func TestCountOpenSkipsResolvedThreads(t *testing.T) {
	threads := []discussion.Thread{
		{FilePath: "a.go"},
		{FilePath: "a.go"},
		{FilePath: "b.go", Status: discussion.StatusResolved},
		{},
	}
	got := blocker.CountOpen(threads)
	if got.Total != 3 || got.ByPath["a.go"] != 2 || len(got.ByPath) != 1 {
		t.Fatalf("CountOpen = %+v", got)
	}
}
