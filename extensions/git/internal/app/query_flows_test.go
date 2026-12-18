package app_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func listThreadsText(
	t *testing.T,
	w *testWorld,
	call invocation.Call,
) string {
	outcome, err := w.router.Tool("list_review_threads", call, "{}")
	if err != nil {
		t.Fatalf("list_review_threads: %v", err)
	}
	return outcome.Result.Text
}

func TestAgentToolsSeeWhatTheReviewPagePosted(t *testing.T) {
	w := newTestWorld(t)
	call := invocation.Call{SpaceID: testSpace, FolderKey: w.repoKey(), OwnedFolder: "o1"}
	if text := listThreadsText(t, w, call); strings.Contains(text, "note") {
		t.Fatalf("before the post: %q", text)
	}
	if _, err := w.router.Action("git.review-post", call, reviewPost); err != nil {
		t.Fatalf("post: %v", err)
	}
	if text := listThreadsText(t, w, call); !strings.Contains(text, "note") {
		t.Fatalf("after the post: %q", text)
	}
}

func TestIdentityComesFromTheGitConfigOfTheCheckout(t *testing.T) {
	w := newTestWorld(t)
	w.repo.Git("config", "user.name", "Ana")
	w.repo.Git("config", "user.email", "ana@example.com")
	result, err := w.router.Action("git.identity", invocation.Call{SpaceID: testSpace, CWD: w.repo.Dir()}, "")
	if err != nil || !strings.Contains(result.Value, "ana@example.com") {
		t.Fatalf("identity = %q, %v", result.Value, err)
	}
}
