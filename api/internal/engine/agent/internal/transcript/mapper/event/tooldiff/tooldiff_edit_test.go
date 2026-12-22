package tooldiff_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
)

func TestTooldiffEdit_AStartedEditShowsItsChange(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		target string
		cwd    string
		before string
		After  string
		want   string
	}{
		"a replacement keeps shared lines as context": {
			"a/b.go", "", "one\ntwo\nthree\n", "one\n2\nthree\n",
			"--- a/a/b.go\n+++ b/a/b.go\n@@ -1,3 +1,3 @@\n one\n-two\n+2\n three\n",
		},
		"new content is a creation": {
			"n.txt", "", "", "hello\nworld",
			"--- /dev/null\n+++ b/n.txt\n@@ -0,0 +1,2 @@\n+hello\n+world\n",
		},
		"nothing to show": {"", "", "a", "b", ""},
		"nothing changed": {"f", "", "same", "same", ""},
		"an absolute path names one file in both headers": {
			"/repo/README.md", "", "a\n", "b\n",
			"--- a/repo/README.md\n+++ b/repo/README.md\n@@ -1,1 +1,1 @@\n-a\n+b\n",
		},
		"a file in the session's directory is named from there": {
			"/ws/repo/src/a.go", "/ws/repo", "a\n", "b\n",
			"--- a/src/a.go\n+++ b/src/a.go\n@@ -1,1 +1,1 @@\n-a\n+b\n",
		},
		"a file outside it keeps its path": {
			"/elsewhere/a.go", "/ws/repo", "a\n", "b\n",
			"--- a/elsewhere/a.go\n+++ b/elsewhere/a.go\n@@ -1,1 +1,1 @@\n-a\n+b\n",
		},
		"context is bounded to three lines each side": {
			"c.go", "", "1\n2\n3\n4\n5\n6\n7\n8\n9\n", "1\n2\n3\n4\nfive\n6\n7\n8\n9\n",
			"--- a/c.go\n+++ b/c.go\n@@ -2,7 +2,7 @@\n 2\n 3\n 4\n-5\n+five\n 6\n 7\n 8\n",
		},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			call := StartedTool(t, &tool.Event{
				ID: "t1", Kind: "edit", Target: tc.target, Cwd: tc.cwd, EditBefore: tc.before, EditAfter: tc.After,
			})

			assert.Equal(t, tc.want, call.Diff)
		})
	}
}

const (
	TestChat   = "chat-1"
	TestRunner = "run-1"
)

func At0() time.Time {
	return time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
}

type ChatRows struct {
	T  *testing.T
	St modelledger.State
}

func NewChatRows(
	t *testing.T,
	rows ...modelledger.Row,
) (
	c *ChatRows,
) {
	t.Helper()
	c = &ChatRows{T: t, St: ledger.Fold(TestChat, nil)}
	c.Commit(rows...)
	return c
}

func LiveChatRows(
	t *testing.T,
) *ChatRows {
	t.Helper()
	return NewChatRows(t, Row(t, modelledger.KindRunnerStarted, "", "", runner.Started{RunnerID: "run-1", Provider: "p1"}))
}

func (c *ChatRows) Commit(
	rows ...modelledger.Row,
) {
	for _, r := range rows {
		r.ChatID, r.Seq = TestChat, c.St.Head()+1
		r.At = At0().Add(time.Duration(r.Seq) * time.Second)
		c.St.Apply(r)
	}
}

func (c *ChatRows) Mapped(
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
) {
	c.T.Helper()
	rows, fx, err := mapper.Map(c.St, ev, src, ingest.Refs{})
	require.NoError(c.T, err)
	c.Commit(rows...)
	return rows, fx
}

func (c *ChatRows) Typed(
	text string,
) string {
	c.T.Helper()
	s := HooksSource()
	s.Prompt = ingest.Prompt{Text: text, Origin: prompt.OriginProvider}
	c.Mapped(canonical.Event{Kind: canonical.HookUserPrompt, TurnID: "pt-1"}, s)
	turn, ok := c.St.RunningTurn()
	require.True(c.T, ok)
	return turn.ID
}

func HooksSource() ingest.Source {
	return ingest.Source{RunnerID: "run-1", Provider: "p1", Held: true, Answerable: true, Channel: model.ChannelHooks}
}

func Row[B any](
	t *testing.T,
	kind modelledger.Kind,
	turnID string,
	scope string,
	body B,
) modelledger.Row {
	t.Helper()
	r, err := modelledger.NewRow(kind, turnID, scope, body)
	require.NoError(t, err)
	return r
}

func BodyOf[B any](
	t *testing.T,
	r modelledger.Row,
) (
	body B,
) {
	t.Helper()
	body, err := modelledger.DecodeBody[B](r)
	require.NoError(t, err)
	return body
}

func StartedTool(
	t *testing.T,
	toolEvent *tool.Event,
) session.ToolCall {
	t.Helper()
	c := LiveChatRows(t)
	c.Typed("go")
	rows, _ := c.Mapped(canonical.Event{Kind: canonical.HookToolPre, Tool: toolEvent}, HooksSource())
	return BodyOf[session.ToolCall](t, rows[0])
}
