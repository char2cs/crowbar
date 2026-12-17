package treerule_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/findingtest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/treerule"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/treespec"
)

const existingSpecDirs = 10

func fixture(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "api")
	files := map[string]string{
		"root.go":                                           "package x\n",
		"go.mod":                                            "module example.com/api\n\ngo 1.26\n",
		"cmd/crowbar/x.go":                                  "package x\n",
		"internal/core/config/x.go":                         "package x\n",
		"internal/app/usecases/x.go":                        "package x\n",
		"internal/engine/agent/x.go":                        "package x\n",
		"internal/engine/git/x.go":                          "package x\n",
		"tests/flows/scenarios/one/x.go":                    "package x\n",
		"internal/engine/agent/internal/thread/x.go":        "package x\n",
		"internal/engine/agent/internal/extra/x.go":         "package x\n",
		"internal/engine/agent/descriptor/descriptors/x.go": "package x\n",
		"internal/engine/agent/testdata/guests/tinygo/x.go": "package x\n",
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func unexpectedLines(root string) []string {
	return []string{
		root + ":1  rule 15  directory . is not in the RFC tree",
		"internal/app/usecases:1  rule 15  directory internal/app/usecases is not in the RFC tree",
		"internal/engine/agent/descriptor/descriptors:1  rule 15  directory internal/engine/agent/descriptor/descriptors is not in the RFC tree",
		"internal/engine/agent/internal/extra:1  rule 15  directory internal/engine/agent/internal/extra is not in the RFC tree",
		"internal/engine/git:1  rule 15  directory internal/engine/git is not in the RFC tree",
	}
}

func assertRunFails(
	t *testing.T,
	run func([]string) ([]finding.Finding, error),
) {
	t.Helper()
	if _, err := run([]string{filepath.Join(fixture(t), "absent")}); err == nil {
		t.Error("expected error")
	}
}

func TestRun(t *testing.T) {
	root := fixture(t)
	findings, err := treerule.Run([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	got := findingtest.Lines(findings, root)
	if !slices.Equal(got, unexpectedLines(root)) {
		t.Errorf("got %q want %q", got, unexpectedLines(root))
	}
}

func TestRunCompleteReportsMissingDirectories(t *testing.T) {
	root := fixture(t)
	findings, err := treerule.RunComplete([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	lines := findingtest.Lines(findings, root)
	missing := slices.DeleteFunc(slices.Clone(lines), func(line string) bool {
		return !strings.Contains(line, "does not exist")
	})
	wantMissing := len(treespec.Directories()) - existingSpecDirs
	if len(missing) != wantMissing {
		t.Errorf("missing = %d want %d", len(missing), wantMissing)
	}
	bus := "internal/engine/bus:1  rule 15  RFC tree directory internal/engine/bus does not exist"
	if !slices.Contains(lines, bus) {
		t.Errorf("no line %q", bus)
	}
	if len(lines)-len(missing) != len(unexpectedLines(root)) {
		t.Errorf("unexpected-directory findings = %d want %d", len(lines)-len(missing), len(unexpectedLines(root)))
	}
}

func TestRunMissingRoot(t *testing.T) {
	tests := []struct {
		name string
		run  func([]string) ([]finding.Finding, error)
	}{
		{name: "run", run: treerule.Run},
		{name: "complete", run: treerule.RunComplete},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertRunFails(t, test.run)
		})
	}
}
