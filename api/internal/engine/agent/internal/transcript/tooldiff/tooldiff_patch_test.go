package tooldiff_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestTooldiffPatch_AFinishedCallKeepsTheProvidersTrueLineNumbers(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	tool := &model.ToolEvent{ID: "t1", Kind: "edit", Target: "/ws/repo/a.go", Cwd: "/ws", Patch: []model.PatchHunk{
		{OldStart: 8, NewStart: 8, Lines: []string{" ctx", "-old", "+new", " tail"}},
		{OldStart: 40, NewStart: 40, Lines: []string{"-gone"}},
	}}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookToolPost, Tool: tool}, mapfix.HooksSource())

	assert.Equal(t, "--- a/repo/a.go\n+++ b/repo/a.go\n"+
		"@@ -8,3 +8,3 @@\n ctx\n-old\n+new\n tail\n"+
		"@@ -40,1 +39,0 @@\n-gone\n", mapfix.BodyOf[ledger.ToolCall](t, rows[0]).Diff)
}

func TestTooldiffPatch_NoHunksIsNoDiff(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	tool := &model.ToolEvent{ID: "t1", Kind: "edit", Target: "a.go"}

	rows, _ := c.Mapped(model.CanonicalEvent{Kind: model.HookToolPost, Tool: tool}, mapfix.HooksSource())

	assert.Empty(t, mapfix.BodyOf[ledger.ToolCall](t, rows[0]).Diff)
}
