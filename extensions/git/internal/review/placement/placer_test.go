package placement_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
)

func TestHistoryPlacesAResolvedThreadToo(t *testing.T) {
	files := &sideFiles{current: map[string]string{"a.go": original}}
	resolved := comment(files, discussion.SideRight, 4, 4)
	resolved.Status = discussion.StatusResolved
	files.current["a.go"] = "new\n" + original

	listed, err := placement.NewHistory(heldThreads{held: []discussion.Thread{resolved}}, files).List("o1")

	if err != nil || listed[0].LineNumber != 5 {
		t.Fatalf("got %+v %v", listed, err)
	}
}
