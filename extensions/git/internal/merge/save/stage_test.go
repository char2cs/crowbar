package save_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/mergedisk"
)

func TestStageTakesThousandsOfFilesAtOnce(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	paths := []string{"a.txt"}
	for at := range 5000 {
		paths = append(paths, fmt.Sprintf("new/[%d] é.txt", at))
		f.Write(f.Parent(), paths[at+1], "n\n")
	}
	if err := os.Remove(filepath.Join(f.Parent(), "a.txt")); err != nil {
		t.Fatal(err)
	}

	if err := f.Service().Stage(f.Parent(), paths); err != nil {
		t.Fatalf("stage: %v", err)
	}

	staged := strings.Split(strings.TrimSuffix(f.In(f.Parent(), "diff", "--cached", "--name-only", "-z"), "\x00"), "\x00")
	slices.Sort(paths)
	if !slices.Equal(staged, paths) {
		t.Fatalf("%d files are staged, want %d", len(staged), len(paths))
	}
}
