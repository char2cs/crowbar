package ignore_test

import (
	"strings"
	"testing"
)

type limitCase struct {
	name    string
	ignore  string
	tooltip string
}

func (c limitCase) run(t *testing.T) {
	w := newWorld()
	w.files[repoRoot+"/.gitignore"] = c.ignore
	w.listing = c.ignore
	requireNoError(t, w.syncer().Sync(space, repo()))
	if w.pushes != 0 || len(w.listCalls) != 1 {
		t.Fatalf("pushes = %d listCalls = %d", w.pushes, len(w.listCalls))
	}
	if got := w.badges[repoKey].Tooltip; !strings.Contains(got, c.tooltip) {
		t.Fatalf("tooltip = %q, want it to contain %q", got, c.tooltip)
	}
}

func TestOverflowRefusesPushWithReason(t *testing.T) {
	tests := []limitCase{
		{name: "too many patterns", ignore: manyLines(1001), tooltip: "1000 ignore patterns"},
		{name: "pattern too long", ignore: strings.Repeat("a", 1025), tooltip: "1024 bytes"},
		{name: "too many bytes", ignore: strings.Repeat(strings.Repeat("b", 1000)+"\n", 66), tooltip: "65536 bytes"},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}
