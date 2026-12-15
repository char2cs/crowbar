package app_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const reviewPost = `{"workspace":"o1","filePath":"README.md","lineNumber":10,"startLine":8,"endLine":12,"side":"left","author":"me","isAgent":false,"body":"note"}`

func TestReviewThreadsPostedThroughTheRouterAreStoredAndListed(t *testing.T) {
	w := newTestWorld(t)
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey()}
	cases := []struct {
		name   string
		action string
		values string
		want   int
	}{
		{"nothing posted", "git.review-list", `{"workspace":"o1"}`, 0},
		{"after one post", "git.review-list", `{"workspace":"o1"}`, 1},
	}
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if index > 0 {
				if _, err := w.router.Action("git.review-post", call, reviewPost); err != nil {
					t.Fatalf("post: %v", err)
				}
			}
			result, err := w.router.Action(tc.action, call, tc.values)
			if err != nil {
				t.Fatalf("%s: %v", tc.action, err)
			}
			var listed []json.RawMessage
			if err = json.Unmarshal([]byte(result.Value), &listed); err != nil || len(listed) != tc.want {
				t.Fatalf("listed = %s, %v; want %d", result.Value, err, tc.want)
			}
		})
	}
}

func TestAddRepoRefusesAFolderOutsideTheSpace(t *testing.T) {
	w := newTestWorld(t)
	call := guest.Call{SpaceID: testSpace}
	_, err := w.router.Action("git.add-repo", call, `{"path":"/elsewhere"}`)
	if guest.AsError(err).Kind != guest.KindRefused {
		t.Fatalf("err = %v, want refused", err)
	}
}
