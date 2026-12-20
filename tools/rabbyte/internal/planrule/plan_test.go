package planrule_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/planrule"
)

func TestRunRejectsMalformedPlan(t *testing.T) {
	path := filepath.Join(t.TempDir(), planFile)
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := planrule.Run([]string{path}); err == nil {
		t.Error("expected a parse error")
	}
}

func TestRunReadsFoldersAndImports(t *testing.T) {
	body := `{"folders":{"api/internal/core/a":["a.go"]},"imports":{"x":["y"]}}`
	assertContains(t, runPlan(t, body), "holds a single source file")
}
