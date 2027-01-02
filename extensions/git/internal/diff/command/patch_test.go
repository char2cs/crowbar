package command_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/command"
)

func TestAPatchIsAskedFromAFileOnOrForSomeFiles(t *testing.T) {
	whole := command.PatchFrom("", "base")
	later := command.PatchFrom("dir/f", "base")
	some := command.Patch(command.ContextFlag, "base", ":(top,literal)f")
	added := strings.Join(command.PatchOfNew("n"), " ")

	if !slices.Equal(whole, command.Patch(command.ContextFlag, "base")) {
		t.Fatalf("whole = %q", whole)
	}
	if want := slices.Insert(slices.Clone(whole), 1, "--skip-to=dir/f"); !slices.Equal(later, want) {
		t.Fatalf("later = %q, want %q", later, want)
	}
	if !strings.HasSuffix(added, "-- /dev/null n") {
		t.Fatalf("added = %q", added)
	}
	if want := append(slices.Clone(whole), ":(top,literal)f"); !slices.Equal(some, want) {
		t.Fatalf("some = %q, want %q", some, want)
	}
}

func TestTheLinesOfNewFilesAreCountedWithoutTheirSubmodules(t *testing.T) {
	asked := strings.Join(command.LinesOfNew([]string{":(top,literal)f"}), " ")
	if !strings.Contains(asked, "--no-recurse-submodules") || !strings.HasSuffix(asked, "-- :(top,literal)f") {
		t.Fatalf("asked = %q", asked)
	}
}
