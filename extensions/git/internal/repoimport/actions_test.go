package repoimport_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

func TestActionsExposeTheirIds(t *testing.T) {
	routes := rootfix.NewWorld().Service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	want := []string{"git.add-repo", "git.change-icon", "git.rename"}
	if !slices.Equal(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
}
