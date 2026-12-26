package admission_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

func movedOutOf(
	t *testing.T,
	f *IngestFixture,
	from string,
	to string,
) {
	t.Helper()
	moved, err := modelledger.NewRow(modelledger.KindMove, "", "", runner.Move{
		Phase: move.Done, RequestID: "m1", To: "ws-b", FromDir: from, ToDir: to,
	})
	require.NoError(t, err)
	_, _, err = f.Ledger.Append(t.Context(), TestChat, moved)
	require.NoError(t, err)
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})
}

func TestGuard_ACallWritingIntoTheFolderTheChatLeftIsDeniedWithoutARecord(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		kind   string
		target string
		cwd    string
		denied bool
	}{
		"an edit in the folder left":           {"edit", "/home/p/note.txt", "/wt/b2", true},
		"an edit that climbs back into it":     {"edit", "../../home/p/x", "/wt/b2", true},
		"an edit in the folder moved to":       {"edit", "/wt/b2/note.txt", "/wt/b2", false},
		"an edit in a sibling folder":          {"edit", "/home/pp/x", "/wt/b2", false},
		"a read of the folder left":            {"read", "/home/p/note.txt", "/wt/b2", false},
		"a command naming the folder left":     {"execute", `echo hi > "/home/p/x"`, "", true},
		"a command naming nothing of the left": {"execute", "echo hi > x", "", false},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := NewIngestFixture(t)
			f.Agent.Denies, f.Agent.Denial = true, `{"denied":true}`
			movedOutOf(t, f, "/home/p", "/wt/b2")
			before := len(f.Rows())

			reply, _, err := f.Dispatch(t, ToolPre(tc.kind, tc.target, tc.cwd))

			require.NoError(t, err)
			assert.Equal(t, tc.denied, string(reply) == `{"denied":true}`)
			assert.Equal(t, tc.denied, len(f.Rows()) == before)
		})
	}
}

func TestGuard_AChatThatNeverMovedIsNotGuarded(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Denies, f.Agent.Denial = true, `{"denied":true}`
	f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: "go"})

	reply, _, err := f.Dispatch(t, ToolPre("edit", "/anywhere/x", ""))

	require.NoError(t, err)
	assert.Empty(t, reply)
}

func TestGuard_ADenialOnlyAnswersAHooksChannelCall(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Denies, f.Agent.Denial = true, `{"denied":true}`
	movedOutOf(t, f, "/home/p", "/wt/b2")

	reply, _, err := f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(),
		ToolPre("edit", "/home/p/note.txt", "/wt/b2"), []byte(`{}`), model.ChannelAPI)

	require.NoError(t, err)
	assert.Empty(t, reply, "an API call has nothing to hand a denial to; it is recorded as it came")
}

func TestGuard_AnAskToWriteIntoAFolderTheChatLeftIsRefusedUnasked(
	t *testing.T,
) {
	f := NewIngestFixture(t)
	f.Agent.Rendered = []byte(`{"decision":"decline"}`)
	movedOutOf(t, f, "/old", TestWorktree)
	f.DispatchOn(t, model.ChannelAPI, canonical.Event{
		Kind: canonical.HookToolPre,
		Tool: &tool.Event{ID: "c1", Name: "fileChange", Kind: "edit", Target: "/old/notes.txt"},
	})
	ask := canonical.Event{
		Kind:   canonical.HookPermission,
		Choice: &choice.Prompt{Kind: "tool_permission", ToolName: "fileChange", ToolTarget: "/old/notes.txt"},
	}

	reply, held, err := f.Ingest.Dispatch(t.Context(), f.Runner, f.Agent.Bundle(), ask, []byte(`{}`), model.ChannelAPI)

	require.NoError(t, err)
	assert.JSONEq(t, `{"decision":"decline"}`, string(reply))
	assert.Empty(t, held)
	assert.Empty(t, f.State(t).PendingAsks(), "no card is raised")
}

func throughALink(
	t *testing.T,
) (
	given string,
	stored string,
) {
	t.Helper()
	base := t.TempDir()
	given = filepath.Join(base, "link")
	require.NoError(t, os.Mkdir(filepath.Join(base, "real"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(base, "real"), given))
	stored, err := filepath.EvalSymlinks(given)
	require.NoError(t, err)
	return given, stored
}

func TestGuard_AFolderStoredResolvedIsGuardedAgainstTheRealPathAnAgentNames(
	t *testing.T,
) {
	given, stored := throughALink(t)
	f := NewIngestFixture(t)
	f.Agent.Denies, f.Agent.Denial = true, `{"denied":true}`
	movedOutOf(t, f, stored, "/wt/b2")
	named, err := filepath.EvalSymlinks(given)
	require.NoError(t, err)

	reply, _, err := f.Dispatch(t, ToolPre("edit", filepath.Join(named, "note.txt"), "/wt/b2"))

	require.NoError(t, err)
	assert.Equal(t, `{"denied":true}`, string(reply))
}

func TestGuard_AFolderMovedIntoStaysWritableInsideTheOneLeft(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		kind   string
		target string
		denied bool
	}{
		"an edit in the folder moved to":      {"edit", "/home/p/repo/note.txt", false},
		"a command in the folder moved to":    {"execute", `echo hi > /home/p/repo/x`, false},
		"an edit beside it in the one left":   {"edit", "/home/p/note.txt", true},
		"an edit in a neighbour of it":        {"edit", "/home/p/repo2/note.txt", true},
		"a command beside it in the one left": {"execute", `echo hi > /home/p/x`, true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := NewIngestFixture(t)
			f.Agent.Denies, f.Agent.Denial = true, `{"denied":true}`
			movedOutOf(t, f, "/home/p", "/home/p/repo")

			reply, _, err := f.Dispatch(t, ToolPre(tc.kind, tc.target, "/home/p/repo"))

			require.NoError(t, err)
			assert.Equal(t, tc.denied, string(reply) == `{"denied":true}`)
		})
	}
}
