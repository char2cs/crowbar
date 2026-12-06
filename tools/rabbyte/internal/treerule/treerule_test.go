package treerule_test

import (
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

func fixture() string {
	return filepath.Join("testdata", "api")
}

func unexpectedLines() []string {
	return []string{
		"testdata/api:1  rule 15  directory . is not in the RFC tree",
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
	if _, err := run([]string{filepath.Join(fixture(), "absent")}); err == nil {
		t.Error("expected error")
	}
}

func TestRun(t *testing.T) {
	findings, err := treerule.Run([]string{fixture()})
	if err != nil {
		t.Fatal(err)
	}
	got := findingtest.Lines(findings, fixture())
	if !slices.Equal(got, unexpectedLines()) {
		t.Errorf("got %q want %q", got, unexpectedLines())
	}
}

func TestRunCompleteReportsMissingDirectories(t *testing.T) {
	findings, err := treerule.RunComplete([]string{fixture()})
	if err != nil {
		t.Fatal(err)
	}
	lines := findingtest.Lines(findings, fixture())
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
	if len(lines)-len(missing) != len(unexpectedLines()) {
		t.Errorf("unexpected-directory findings = %d want %d", len(lines)-len(missing), len(unexpectedLines()))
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
