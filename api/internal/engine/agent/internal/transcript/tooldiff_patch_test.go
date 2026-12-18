package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func TestTooldiffPatch_AFinishedCallKeepsTheProvidersTrueLineNumbers(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	tool := &modeltool.Event{ID: "t1", Kind: "edit", Target: "/ws/repo/a.go", Cwd: "/ws", Patch: []modeltool.PatchHunk{
		{OldStart: 8, NewStart: 8, Lines: []string{" ctx", "-old", "+new", " tail"}},
		{OldStart: 40, NewStart: 40, Lines: []string{"-gone"}},
	}}

	rows, _ := c.mapped(canonical.Event{Kind: hook.ToolPost, Tool: tool}, hooksSource())

	assert.Equal(t, "--- a/repo/a.go\n+++ b/repo/a.go\n"+
		"@@ -8,3 +8,3 @@\n ctx\n-old\n+new\n tail\n"+
		"@@ -40,1 +39,0 @@\n-gone\n", bodyOf[ledger.ToolCall](t, rows[0]).Diff)
}

func TestTooldiffPatch_NoHunksIsNoDiff(
	t *testing.T,
) {
	c := liveChatRows(t)
	c.typed("go")
	tool := &modeltool.Event{ID: "t1", Kind: "edit", Target: "a.go"}

	rows, _ := c.mapped(canonical.Event{Kind: hook.ToolPost, Tool: tool}, hooksSource())

	assert.Empty(t, bodyOf[ledger.ToolCall](t, rows[0]).Diff)
}
