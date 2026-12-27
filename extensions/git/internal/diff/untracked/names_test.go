package untracked_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
)

func TestNamesVisitsNewFilesUntilItIsToldToStop(t *testing.T) {
	var seen []string
	err := untracked.Names(scriptedGit{list: out(newNames)}, "/r", func(path string) error {
		seen = append(seen, path)
		if path == "c.txt" {
			return output.ErrEnough
		}
		return nil
	})
	if want := []string{"a.txt", "b.png", "c.txt"}; err != nil || !slices.Equal(seen, want) {
		t.Fatalf("seen = %q, %v; want %q", seen, err, want)
	}
}
