package layerrule_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/findingtest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/layerrule"
)

type pair struct {
	name string
	from string
	to   string
	want string
}

func assertPair(
	t *testing.T,
	test pair,
) {
	t.Helper()
	got := layerrule.Violation(layerrule.Classify(test.from), layerrule.Classify(test.to))
	if test.want == "" && got != "" {
		t.Errorf("got %q want no violation", got)
	}
	if !strings.Contains(got, test.want) {
		t.Errorf("got %q want it to contain %q", got, test.want)
	}
}

func assertPairs(
	t *testing.T,
	pairs []pair,
) {
	t.Helper()
	for _, test := range pairs {
		t.Run(test.name, func(t *testing.T) {
			assertPair(t, test)
		})
	}
}

func assertRunFails(
	t *testing.T,
	root string,
) {
	t.Helper()
	if _, err := layerrule.Run([]string{root}); err == nil {
		t.Error("expected error")
	}
}

func TestRun(t *testing.T) {
	root := filepath.Join("testdata", "api")
	findings, err := layerrule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	got := findingtest.Lines(findings, root)
	want := []string{
		"internal/adapter/adapter.go:5  rule 17  imports app/usecase/thread: adapter imports domain and core only",
		"internal/app/usecase/thread/thread.go:5  rule 17  imports app/usecase/folder: usecase imports flow, repository and engine roots only, never another usecase",
		"internal/core/config/config.go:5  rule 17  imports adapter: core imports domain and core only",
		"internal/engine/agent/agent.go:6  rule 17  imports engine/bus: an engine never imports another engine; declare a port",
		"internal/engine/agent/internal/thread/thread.go:5  rule 17  imports engine/agent: an engine stage never imports its own root",
		"tests/boot/boot.go:5  rule 17  imports api: only internal.go and cmd import api",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name string
		root string
	}{
		{name: "no go.mod", root: filepath.Join("testdata", "nomodule")},
		{name: "missing root", root: filepath.Join("testdata", "absent")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertRunFails(t, test.root)
		})
	}
}

func TestViolationAllowsParentToImportChild(t *testing.T) {
	assertPairs(t, []pair{
		{name: "engine root to stage", from: "internal/engine/agent", to: "internal/engine/agent/internal/thread"},
		{name: "adapter root to migration", from: "internal/adapter", to: "internal/adapter/migration"},
		{name: "domain root to child", from: "internal/domain", to: "internal/domain/space"},
	})
}
