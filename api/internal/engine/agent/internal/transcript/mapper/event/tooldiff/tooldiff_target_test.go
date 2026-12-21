package tooldiff_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/tooldifffix"
)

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
			call := tooldifffix.StartedTool(t, &modeltool.Event{ID: "t1", Kind: tc.kind, Target: tc.target, Cwd: "/ws/repo"})

			assert.Equal(t, tc.want, call.Target)
		})
	}
}

func TestTooldiffTarget_ATargetWithNoSessionDirectoryIsLeftAsGiven(
	t *testing.T,
) {
	call := tooldifffix.StartedTool(t, &modeltool.Event{ID: "t1", Kind: "read", Target: "/ws/repo/a.go"})

	assert.Equal(t, "/ws/repo/a.go", call.Target)
}

func TestTooldiffTarget_ACallsOwnProviderDiffIsUsedWhole(
	t *testing.T,
) {
	own := "--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-a\n+b\n"
	c := mapfix.LiveChatRows(t)
	c.Typed("go")
	tool := &modeltool.Event{ID: "t1", Kind: "edit", Target: "a.go", Diff: own, EditBefore: "x", EditAfter: "y"}

	started, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPre, Tool: tool}, mapfix.HooksSource())
	finished, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPost, Tool: tool}, mapfix.HooksSource())

	assert.Equal(t, own, mapfix.BodyOf[session.ToolCall](t, started[0]).Diff)
	assert.Equal(t, own, mapfix.BodyOf[session.ToolCall](t, finished[0]).Diff)
}
