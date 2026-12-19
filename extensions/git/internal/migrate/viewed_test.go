package migrate_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/migrate/internal/assert"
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
	assert.RequireEqual(t, found, true)
	assert.RequireEqual(t, got, `{"a.go":"sig-a","b.go":"sig-b"}`)
	assert.RequireEqual(t, strings.Join(r.keys(), ","), "review/"+worktreeKey+"/viewed")
}
