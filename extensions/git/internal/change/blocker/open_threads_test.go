package blocker_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/change/blocker"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestCountOpenSkipsResolvedThreads(t *testing.T) {
	threads := []review.Thread{
		{FilePath: "a.go"},
		{FilePath: "a.go"},
		{FilePath: "b.go", Status: review.StatusResolved},
		{},
	}
	got := blocker.CountOpen(threads)
	if got.Total != 3 || got.ByPath["a.go"] != 2 || len(got.ByPath) != 1 {
		t.Fatalf("CountOpen = %+v", got)
	}
}
