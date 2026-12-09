package migrate_test

import (
	"strings"
	"testing"
)

func TestRunCarriesViewedMarksUnderTheReviewNamespace(t *testing.T) {
	r := newRig(t)
	r.provide(
		entry("review/"+worktreeKey, `{"a.go":"sig-a","b.go":"sig-b"}`),
		entry("review/"+repoKey, `{}`),
	)
	if err := r.service.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	got, found := r.stored("review/" + worktreeKey + "/viewed")
	requireEqual(t, found, true)
	requireEqual(t, got, `{"a.go":"sig-a","b.go":"sig-b"}`)
	requireEqual(t, strings.Join(r.keys(), ","), "review/"+worktreeKey+"/viewed")
}
