package agent_test

import (
	"os"
	"testing"

	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

const codex = "codex"

func (w world) liveAPIRunner(
	t *testing.T,
	threadID string,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	w.seedTurnedSession(t, threadID)
	return w.bindAPIRunner(t, threadID)
}

func (w world) liveUnturnedAPIRunner(
	t *testing.T,
	threadID string,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	w.seedSession(t, threadID)
	return w.bindAPIRunner(t, threadID)
}

func (w world) seedSession(
	t *testing.T,
	threadID string,
) {
	t.Helper()
	_, err := w.agent.Threads().Create(t.Context(), agent.ThreadSpec{
		ID: threadID, SpaceID: spaceID, Folder: folderKey, ProviderID: codex, Surface: agent.SurfaceChat,
	})
	require.NoError(t, err)
	bound, err := modelledger.NewRow(modelledger.KindSessionBound, "", "", session.Bound{
		Provider: codex, SessionID: "S1", Cause: runner.CauseAssigned,
	})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, bound)
	require.NoError(t, err)
}

func (w world) seedTurnedSession(
	t *testing.T,
	threadID string,
) {
	t.Helper()
	w.seedSession(t, threadID)
	started, err := modelledger.NewRow(modelledger.KindTurnStarted, "T-1", "", session.TurnStarted{Provider: codex, SessionID: "S1"})
	require.NoError(t, err)
	ended, err := modelledger.NewRow(modelledger.KindTurnEnded, "T-1", "", ledgerturn.Ended{Status: string(prompt.TurnStatusDone)})
	require.NoError(t, err)
	_, _, err = w.ledger.Append(t.Context(), threadID, started, ended)
	require.NoError(t, err)
}

func (w world) bindAPIRunner(
	t *testing.T,
	threadID string,
) *link.Conn[protocol.Conn, *spawn.AliasDescriptor] {
	t.Helper()
	stages := agent.StagesOf(w.agent)
	d, err := stages.Descriptors.Get(t.Context(), codex, nil)
	require.NoError(t, err)
	in, out, linePeer := peer.StdioPipe(t)
	go serveHandshake(linePeer)
	driver, err := protocol.StartAPIDriver(t.Context(), d, protocol.JSONRPCStdio{In: in, Out: out}, nil)
	require.NoError(t, err)
	conn := link.NewConn[protocol.Conn, *spawn.AliasDescriptor](driver, func() {}, func() {})
	conn.Agent, conn.Template = d, template.Values{Cwd: folderDir, ChatID: threadID, Tmp: t.TempDir()}
	require.NoError(t, stages.Live.Table.Add(model.Runner{ID: "r1", ProviderID: codex, CurrentChatID: threadID}))
	stages.Live.Table.MarkStarted("r1")
	stages.Live.Conns.Set("r1", conn)
	return conn
}

func serveHandshake(
	linePeer *peer.LinePeer,
) {
	var hello struct {
		ID any `json:"id"`
	}
	if linePeer.ReadJSON(&hello) != nil {
		return
	}
	if linePeer.WriteJSON(map[string]any{"id": hello.ID, "result": map[string]string{}}) != nil {
		return
	}
	_, _ = linePeer.Read()
	_, _ = linePeer.Read()
}

func TestThreadsSetSurface_HandsTheAPIProcessOverToTheNativeView(t *testing.T) {
	w := newWorld(t)
	conn := w.liveAPIRunner(t, "t1")
	live := agent.StagesOf(w.agent).Live

	got, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Equal(t, "session-1", got)
	require.Len(t, w.terminal.created, 1)
	assert.Equal(t, os.Args[0], w.terminal.created[0][0])
	assert.Equal(t, []string{"resume", "S1"}, w.terminal.created[0][2:4])
	assert.True(t, conn.Detached())
	_, connected := live.Conns.Get("r1")
	assert.False(t, connected)
	view, showing := live.Attached.Get("r1")
	assert.True(t, showing)
	assert.Equal(t, "S1", view.Template.Session)
	assert.Equal(t, agent.SurfaceTerminal, live.Surfaces.Get("r1"))
	_, running := live.Table.ByRunner("r1")
	assert.True(t, running)
}

func TestThreadsSetSurface_KeepsTheAPIProcessWhenTheConversationHasNotTurned(t *testing.T) {
	w := newWorld(t)
	conn := w.liveUnturnedAPIRunner(t, "t1")

	got, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Empty(t, w.terminal.created)
	assert.False(t, conn.Detached())
}

func TestThreadsSetSurface_RefusesTheNativeViewWhileATurnRuns(t *testing.T) {
	w := newWorld(t)
	conn := w.liveAPIRunner(t, "t1")
	agent.StagesOf(w.agent).Live.Running.Begin("t1")

	_, err := w.agent.Threads().SetSurface(t.Context(), "t1", agent.SurfaceTerminal)

	require.ErrorIs(t, err, record.ErrBusy)
	assert.False(t, conn.Detached())
}
