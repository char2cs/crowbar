package tooldiff_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

func TestTooldiffPatch_AFinishedCallKeepsTheProvidersTrueLineNumbers(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	tool := &modeltool.Event{ID: "t1", Kind: "edit", Target: "/ws/repo/a.go", Cwd: "/ws", Patch: []modeltool.PatchHunk{
		{OldStart: 8, NewStart: 8, Lines: []string{" ctx", "-old", "+new", " tail"}},
		{OldStart: 40, NewStart: 40, Lines: []string{"-gone"}},
	}}

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPost, Tool: tool}, HooksSource())

	assert.Equal(t, "--- a/repo/a.go\n+++ b/repo/a.go\n"+
		"@@ -8,3 +8,3 @@\n ctx\n-old\n+new\n tail\n"+
		"@@ -40,1 +39,0 @@\n-gone\n", BodyOf[session.ToolCall](t, rows[0]).Diff)
}

func TestTooldiffPatch_NoHunksIsNoDiff(
	t *testing.T,
) {
	c := LiveChatRows(t)
	c.Typed("go")
	tool := &modeltool.Event{ID: "t1", Kind: "edit", Target: "a.go"}

	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPost, Tool: tool}, HooksSource())

	assert.Empty(t, BodyOf[session.ToolCall](t, rows[0]).Diff)
}
