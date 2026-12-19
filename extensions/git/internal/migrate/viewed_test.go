package migrate_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate/internal/fixture/rootfix"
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
	rootfix.RequireEqual(t, found, true)
	rootfix.RequireEqual(t, got, `{"a.go":"sig-a","b.go":"sig-b"}`)
	rootfix.RequireEqual(t, strings.Join(r.keys(), ","), "review/"+worktreeKey+"/viewed")
}
