package scan_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

// Outlines are cut from a whole-branch patch inside one call, and it only bites
// under wasm, where a path left pointing into the patch is costly to collect.
func TestAWholeBranchPatchIsOutlinedInsideTheCallBudget(t *testing.T) {
	const files, collections = 20000, 10
	var patch strings.Builder
	for i := range files {
		path := "app/desktop/crates/some/module/file" + strconv.Itoa(i) + ".rs"
		patch.WriteString("diff --git a/" + path + " b/" + path + "\n--- a/" + path + "\n+++ b/" + path + "\n")
		patch.WriteString("@@ -1 +1 @@\n-before the change\n+after the change\n")
	}
	text := patch.String()
	started := time.Now()

	outlined := scan.Outline(text)
	// Answering with the outlines allocates, so the call collects with them held.
	for range collections {
		runtime.GC()
	}

	if len(outlined) != files {
		t.Fatalf("outlined %d files, want %d", len(outlined), files)
	}
	if took := time.Since(started); took > 2*time.Second {
		t.Fatalf("%d files took %v", files, took)
	}
}
