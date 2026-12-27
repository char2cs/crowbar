package command_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
)

func TestSpecGroupsStayShortEnoughForACommandAndKeepEveryPath(t *testing.T) {
	const longest = 96 * 1024
	paths := []string{"a", strings.Repeat("b", 60_000), strings.Repeat("c", 60_000), "d", strings.Repeat("e", 2*longest), "f"}

	groups := command.SpecGroups(paths)

	want := make([]string, 0, len(paths))
	for _, path := range paths {
		want = append(want, ":(top,literal)"+path)
	}
	if got := slices.Concat(groups...); !slices.Equal(got, want) {
		t.Fatalf("the groups hold %d paths, want %d in order", len(got), len(want))
	}
	for _, group := range groups {
		if len(group) > 1 && len(strings.Join(group, " ")) > longest {
			t.Fatalf("a group of %d paths is longer than %d", len(group), longest)
		}
	}
	if len(groups) != 4 {
		t.Fatalf("groups = %d, want 4", len(groups))
	}
	if none := command.SpecGroups(nil); len(none) != 0 {
		t.Fatalf("no paths made %d groups", len(none))
	}
}
