package placement_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
)

type heldThreads struct {
	held []discussion.Thread
}

func (h heldThreads) List(string) (
	threads []discussion.Thread,
	err error,
) {
	return h.held, nil
}

func TestListingListsThreadsWhereTheirLinesAreNow(t *testing.T) {
	files := &sideFiles{current: map[string]string{"a.go": original}}
	held := heldThreads{held: []discussion.Thread{comment(files, discussion.SideRight, 4, 4)}}
	files.current["a.go"] = "new\n" + original
	lister := placement.NewListing(held, files)

	listed, err := lister.List("o1")

	moved := err == nil && len(listed) == 1
	if !moved || listed[0].LineNumber != 5 {
		t.Fatalf("got %+v %v", listed, err)
	}
}
