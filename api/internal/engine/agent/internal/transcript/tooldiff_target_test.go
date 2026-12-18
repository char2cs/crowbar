package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func startedTool(
	t *testing.T,
	tool *modeltool.Event,
) ledger.ToolCall {
	t.Helper()
	c := liveChatRows(t)
	c.typed("go")
	rows, _ := c.mapped(canonical.Event{Kind: hook.ToolPre, Tool: tool}, hooksSource())
	return bodyOf[ledger.ToolCall](t, rows[0])
}

func TestTooldiffTarget_AReadOrEditedFileIsNamedFromTheSessionAndOtherTargetsAreLeft(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		kind   string
		target string
		want   string
	}{
		"a read inside the session":  {"read", "/ws/repo/src/a.go", "src/a.go"},
		"an edit inside the session": {"edit", "/ws/repo/src/a.go", "src/a.go"},
		"a read outside it":          {"read", "/etc/hosts", "/etc/hosts"},
		"a command":                  {"execute", "/ws/repo/run.sh", "/ws/repo/run.sh"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			call := startedTool(t, &modeltool.Event{ID: "t1", Kind: tc.kind, Target: tc.target, Cwd: "/ws/repo"})

			assert.Equal(t, tc.want, call.Target)
		})
	}
}

func TestTooldiffTarget_ATargetWithNoSessionDirectoryIsLeftAsGiven(
	t *testing.T,
) {
	call := startedTool(t, &modeltool.Event{ID: "t1", Kind: "read", Target: "/ws/repo/a.go"})

	assert.Equal(t, "/ws/repo/a.go", call.Target)
}

func TestTooldiffTarget_ACallsOwnProviderDiffIsUsedWhole(
	t *testing.T,
) {
	own := "--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-a\n+b\n"
	c := liveChatRows(t)
	c.typed("go")
	tool := &modeltool.Event{ID: "t1", Kind: "edit", Target: "a.go", Diff: own, EditBefore: "x", EditAfter: "y"}

	started, _ := c.mapped(canonical.Event{Kind: hook.ToolPre, Tool: tool}, hooksSource())
	finished, _ := c.mapped(canonical.Event{Kind: hook.ToolPost, Tool: tool}, hooksSource())

	assert.Equal(t, own, bodyOf[ledger.ToolCall](t, started[0]).Diff)
	assert.Equal(t, own, bodyOf[ledger.ToolCall](t, finished[0]).Diff)
}
