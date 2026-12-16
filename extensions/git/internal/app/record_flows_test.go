package app_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const reviewPost = `{"workspace":"o1","filePath":"README.md","lineNumber":10,"startLine":8,"endLine":12,"side":"left","author":"me","isAgent":false,"body":"note"}`

func listedThreads(
	t *testing.T,
	w *testWorld,
) int {
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey()}
	result, err := w.router.Action("git.review-list", call, `{"workspace":"o1"}`)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listed []json.RawMessage
	if err = json.Unmarshal([]byte(result.Value), &listed); err != nil {
		t.Fatalf("payload %q: %v", result.Value, err)
	}
	return len(listed)
}

func TestReviewThreadsPostedThroughTheRouterAreStoredAndListed(t *testing.T) {
	w := newTestWorld(t)
	if got := listedThreads(t, w); got != 0 {
		t.Fatalf("before the post: %d threads", got)
	}
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey()}
	if _, err := w.router.Action("git.review-post", call, reviewPost); err != nil {
		t.Fatalf("post: %v", err)
	}
	if got := listedThreads(t, w); got != 1 {
		t.Fatalf("after the post: %d threads", got)
	}
}

func TestAddRepoRefusesAFolderOutsideTheSpace(t *testing.T) {
	w := newTestWorld(t)
	_, err := w.router.Action("git.add-repo", guest.Call{SpaceID: testSpace}, `{"path":"/elsewhere"}`)
	if guest.AsError(err).Kind != guest.KindRefused {
		t.Fatalf("err = %v, want refused", err)
	}
}
