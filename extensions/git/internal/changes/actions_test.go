package change_test

import (
	"reflect"
	"sort"
	"testing"

	changes "github.com/char2cs/crowbar/extensions/git/internal/changes"
)

func TestActionsExposeGitStatus(t *testing.T) {
	routes := newWorld().service().Actions()
	ids := make([]string, 0, len(routes))
	for id := range routes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if !reflect.DeepEqual(ids, []string{"git.status"}) || changes.ActionStatus != "git.status" {
		t.Fatalf("ids = %v", ids)
	}
}
