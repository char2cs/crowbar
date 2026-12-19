package integrate_test

import (
	"sort"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
)

func TestActionsExposeTheirIds(t *testing.T) {
	routes, retry := rootfix.NewWorld().Service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	want := []string{"git.commit", "git.merge", "git.reparent", "git.set-merge-strategy"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for index := range want {
		if ids[index] != want[index] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}
	if retry == nil {
		t.Fatal("retry is nil")
	}
}
