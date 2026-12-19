package collect_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

type limitCase struct {
	Name    string
	ignore  string
	tooltip string
}

func (c limitCase) Run(t *testing.T) {
	w := world.New()
	w.Files[world.RepoRoot+"/.gitignore"] = c.ignore
	w.Listing = c.ignore
	world.RequireNoError(t, w.Syncer().Sync(world.Space, world.Repo()))
	if w.Pushes != 0 || len(w.ListCalls) != 1 {
		t.Fatalf("pushes = %d listCalls = %d", w.Pushes, len(w.ListCalls))
	}
	if got := w.Badges[world.RepoKey].Tooltip; !strings.Contains(got, c.tooltip) {
		t.Fatalf("tooltip = %q, want it to contain %q", got, c.tooltip)
	}
}

func TestOverflowRefusesPushWithReason(t *testing.T) {
	tests := []limitCase{
		{Name: "too many patterns", ignore: world.ManyLines(1001), tooltip: "1000 ignore patterns"},
		{Name: "pattern too long", ignore: strings.Repeat("a", 1025), tooltip: "1024 bytes"},
		{Name: "too many bytes", ignore: strings.Repeat(strings.Repeat("b", 1000)+"\n", 66), tooltip: "65536 bytes"},
	}
	for _, test := range tests {
		t.Run(test.Name, test.Run)
	}
}
