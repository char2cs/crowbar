package planrule_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/finding"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/planrule"
)

const planFile = "plan.json"

func runPlan(
	t *testing.T,
	body string,
) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), planFile)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	findings, err := planrule.Run([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	return finding.Strings(findings)
}

func assertContains(
	t *testing.T,
	lines []string,
	want string,
) {
	t.Helper()
	if want == "" {
		if len(lines) != 0 {
			t.Errorf("got %v want no findings", lines)
		}
		return
	}
	if !strings.Contains(strings.Join(lines, "\n"), want) {
		t.Errorf("got %v want a line containing %q", lines, want)
	}
}

func TestRunClean(t *testing.T) {
	body := `{"folders":{"api/internal/core/config":["config.go","loader.go"]},"imports":{}}`
	assertContains(t, runPlan(t, body), "")
}

func TestRunRequiresOnePlanFile(t *testing.T) {
	if _, err := planrule.Run(nil); err == nil {
		t.Error("expected an error without a plan file")
	}
	if _, err := planrule.Run([]string{filepath.Join(t.TempDir(), "absent.json")}); err == nil {
		t.Error("expected an error for a missing plan file")
	}
}
