package app_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestAgentToolsSeeWhatTheReviewPagePosted(t *testing.T) {
	w := newTestWorld(t)
	call := guest.Call{SpaceID: testSpace, FolderKey: w.repoKey(), OwnedFolder: "o1"}
	cases := []struct {
		name string
		tool string
		want string
	}{
		{"no threads yet", "list_review_threads", "No review threads"},
		{"a posted thread", "list_review_threads", "note"},
	}
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if index > 0 {
				if _, err := w.router.Action("git.review-post", call, reviewPost); err != nil {
					t.Fatalf("post: %v", err)
				}
			}
			outcome, err := w.router.Tool(tc.tool, call, "{}")
			if err != nil {
				t.Fatalf("%s: %v", tc.tool, err)
			}
			if !strings.Contains(outcome.Result.Text, tc.want) {
				t.Fatalf("text = %q, want it to contain %q", outcome.Result.Text, tc.want)
			}
		})
	}
}

func TestIdentityComesFromTheGitConfigOfTheCheckout(t *testing.T) {
	w := newTestWorld(t)
	w.repo.Git("config", "user.name", "Ana")
	w.repo.Git("config", "user.email", "ana@example.com")
	call := guest.Call{SpaceID: testSpace, CWD: w.repo.Dir()}
	result, err := w.router.Action("git.identity", call, "")
	if err != nil {
		t.Fatalf("identity: %v", err)
	}
	if !strings.Contains(result.Value, "ana@example.com") {
		t.Fatalf("identity = %s", result.Value)
	}
}
