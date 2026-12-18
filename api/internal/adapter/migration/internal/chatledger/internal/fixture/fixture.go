package fixture

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	glebarez "github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	runpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/run"
	turnpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func At(
	h int,
	m int,
	s int,
) time.Time {
	return time.Date(2026, 9, 1, h, m, s, 0, time.UTC)
}

func Ptr(t time.Time) *time.Time { return &t }

func ChatA() legacychat.Chat {
	const chat = "chat-a"
	return legacychat.Chat{
		ChatID: chat,
		Conversations: []dialogue.Conversation{
			{ChatID: chat, ProviderID: "claude", SessionID: "S-old", FirstSeenAt: At(10, 0, 0), LastActiveAt: At(10, 30, 0)},
			{ChatID: chat, ProviderID: "claude", SessionID: "S-new", FirstSeenAt: At(10, 40, 0), LastActiveAt: At(10, 45, 0)},
		},
		Turns:         chatATurns(chat),
		Tools:         chatATools(chat),
		Subagents:     chatASubagents(chat),
		Interruptions: chatAInterruptions(chat),
		Choices:       chatAChoices(chat),
		Prompts:       chatAPrompts(),
	}
}

func chatATurns(
	chat string,
) []turnpkg.Turn {
	turn := func(
		id string,
		role string,
		seq int64,
		order int64,
		start time.Time,
		end *time.Time,
		text string,
	) turnpkg.Turn {
		return turnpkg.Turn{
			ID: id, ChatID: chat, Role: role, ProviderID: "claude", RunnerID: "run-1", SessionID: "S-old",
			Text: text, Seq: seq, DisplayOrder: order, StartedAt: start, EndedAt: end,
		}
	}
	turns := []turnpkg.Turn{
		turn("req-1", convert.RoleUser, 1, 1, At(10, 1, 0), nil, "first prompt"),
		turn("msg-1", convert.RoleAssistant, 3, 1, At(10, 2, 0), Ptr(At(10, 2, 30)), "first answer"),
		turn("u-2", convert.RoleUser, 4, 2, At(10, 5, 0), nil, "typed in the CLI"),
		turn("msg-2", convert.RoleAssistant, 7, 2, At(10, 6, 0), Ptr(At(10, 6, 30)), "second answer"),
		turn("u-3", convert.RoleUser, 9, 3, At(10, 12, 0), nil, "third prompt"),
		turn("msg-3", convert.RoleAssistant, 11, 3, At(10, 14, 0), Ptr(At(10, 14, 30)), "third answer"),
		turn("h-1", convert.RoleHarness, 12, 4, At(10, 15, 0), nil, "harness note"),
		turn("n-1", convert.RoleNotice, 13, 4, At(10, 16, 0), nil, "usage limit reached"),
	}
	turns[1].Effort, turns[1].Plan = "high", `[{"text":"look","status":"completed"}]`
	return turns
}

func chatATools(
	chat string,
) []turnpkg.Tool {
	return []turnpkg.Tool{
		{
			ID: "t-1", TurnID: "open-chat-a-run-1", ChatID: chat, Name: "Read", Kind: "read", Seq: 2,
			Locations: `[{"path":"/w/a.go","line":3}]`, RequestRef: "req/t-1", ResultRef: "res/t-1",
			Status: "ok", DurationMS: 40, StartedAt: At(10, 1, 30), EndedAt: Ptr(At(10, 1, 31)),
		},
		{
			ID: "t-2", ChatID: chat, Name: "Bash", Kind: "execute", SubagentID: "sa-1", Seq: 6,
			RequestRef: "req/t-2", ResultRef: "res/t-2", Status: "error", Error: "exit 1",
			StartedAt: At(10, 5, 40), EndedAt: Ptr(At(10, 5, 41)),
		},
	}
}

func chatASubagents(
	chat string,
) []turnpkg.Subagent {
	return []turnpkg.Subagent{
		{
			ID: "sa-1", TurnID: "msg-2", ChatID: chat, AgentType: "explore", Seq: 5,
			Messages: `[{"text":"looking"},{"text":"found it"}]`, StartedAt: At(10, 5, 30), EndedAt: Ptr(At(10, 5, 50)),
		},
		{ID: "sa-2", TurnID: "msg-3", ChatID: chat, AgentType: "general", Seq: 10, StartedAt: At(10, 13, 0)},
	}
}

func chatAInterruptions(
	chat string,
) []turnpkg.Interruption {
	return []turnpkg.Interruption{
		{ID: "i-2", TurnID: "msg-1", ChatID: chat, Kind: convert.KindPermission, Seq: 2, DisplayOrder: 1, At: At(10, 1, 40)},
		{
			ID: "i-1", TurnID: "msg-2", ChatID: chat, Kind: convert.KindCompaction, Seq: 8, DisplayOrder: 2,
			At: At(10, 7, 0), ResolvedAt: Ptr(At(10, 7, 10)),
		},
	}
}

func chatAChoices(
	chat string,
) []dialogue.Choice {
	return []dialogue.Choice{
		{
			ID: "ch-1", TurnID: "msg-1", ChatID: chat, Kind: "tool_permission", ToolID: "t-1", ToolName: "Read",
			Title: "Allow Read?", Options: `[{"id":"allow","kind":"allow","label":"Allow"}]`, Seq: 2,
			At: At(10, 1, 40), ResolvedAt: Ptr(At(10, 1, 45)), Resolution: "answered", AnsweredOptionIDs: `["allow"]`,
		},
	}
}

func chatAPrompts() []dialogue.Prompt {
	return []dialogue.Prompt{
		{RequestID: "req-1", Text: "first prompt", State: "accepted", ProviderID: "claude", CreatedAt: At(10, 0, 50), UpdatedAt: At(10, 1, 0)},
		{RequestID: "req-9", Text: "lost prompt", State: "uncertain", ProviderID: "claude", CreatedAt: At(10, 20, 0), UpdatedAt: At(10, 20, 5)},
	}
}

func ChatB() legacychat.Chat {
	const p, chat = "codex", "chat-b"
	return legacychat.Chat{
		ChatID: chat,
		Conversations: []dialogue.Conversation{
			{ChatID: chat, ProviderID: p, SessionID: "S-b", FirstSeenAt: At(9, 0, 0), LastActiveAt: At(9, 30, 0)},
		},
		Turns: []turnpkg.Turn{
			{ID: "u-b1", ChatID: chat, Role: convert.RoleUser, ProviderID: p, RunnerID: "run-b", Text: "hi", Seq: 1, DisplayOrder: 1, StartedAt: At(9, 1, 0)},
			{
				ID: "msg-b1", ChatID: chat, Role: convert.RoleAssistant, ProviderID: p, RunnerID: "run-b", Text: "hello", Seq: 2, DisplayOrder: 1,
				StartedAt: At(9, 2, 0), EndedAt: Ptr(At(9, 2, 5)),
			},
			{ID: "u-b2", ChatID: chat, Role: convert.RoleUser, ProviderID: p, RunnerID: "run-b", Text: "and then", Seq: 3, DisplayOrder: 2, StartedAt: At(9, 10, 0)},
		},
		Interruptions: []turnpkg.Interruption{
			{ID: "i-b1", TurnID: "open-chat-b-run-b", ChatID: chat, Kind: group.KindInferred, Seq: 4, DisplayOrder: 2, At: At(9, 11, 0)},
		},
	}
}

func Nobody(
	string,
	string,
) (
	string,
	bool,
) {
	return "", false
}

func Convert(
	t *testing.T,
	in legacychat.Chat,
	owner output.Owner,
) output.Result {
	t.Helper()
	res, err := convert.Chat(in, owner)
	require.NoError(t, err)
	return res
}

func RowsOf(
	res output.Result,
	kind ledger.Kind,
) (
	out []ledger.Row,
) {
	for _, r := range res.Rows {
		if r.Kind == kind {
			out = append(out, r)
		}
	}
	return out
}

func Body[B any](
	t *testing.T,
	r ledger.Row,
) (
	b B,
) {
	t.Helper()
	b, err := ledger.DecodeBody[B](r)
	require.NoError(t, err)
	return b
}

func Writable(
	t *testing.T,
	path string,
	ddl ...string,
) *sql.DB {
	t.Helper()
	db, err := sql.Open(glebarez.DriverName, path)
	require.NoError(t, err)
	db.SetMaxOpenConns(1)
	_, err = db.ExecContext(t.Context(), "PRAGMA journal_mode=WAL")
	require.NoError(t, err)
	for _, stmt := range ddl {
		_, err = db.ExecContext(t.Context(), strings.Replace(stmt, "CREATE TABLE ", "CREATE TABLE IF NOT EXISTS ", 1))
		require.NoError(t, err)
	}
	return db
}

func Records(chat legacychat.Chat) int64 {
	return int64(len(chat.Conversations) + len(chat.Turns) + len(chat.Tools) + len(chat.Subagents) +
		len(chat.Interruptions) + len(chat.Choices) + len(chat.Prompts) + len(chat.Unreadable))
}

func WriteLegacy(
	t *testing.T,
	h home.Home,
	chats ...legacychat.Chat,
) {
	t.Helper()
	runner := Writable(t, filepath.Join(fixture.StoreDir(t, h), legacydb.RunnerDB), legacydb.ConversationsDDL, legacydb.RunnersDDL)
	activity := Writable(t, filepath.Join(h.Store(), legacydb.ActivityDB), legacydb.TurnsDDL, legacydb.ToolCallsDDL, legacydb.SubagentsDDL, legacydb.InterruptionsDDL, legacydb.ChoicesDDL)
	for _, chat := range chats {
		for _, c := range chat.Conversations {
			insert(t, runner, "agent_chat_conversations", map[string]any{
				"chat_id": c.ChatID, "session_id": c.SessionID, "provider_id": c.ProviderID,
				"first_seen_at": c.FirstSeenAt, "last_active_at": c.LastActiveAt,
			})
		}
		for _, r := range chat.Runners {
			insert(t, runner, "agent_runners", map[string]any{"id": r.ID, "current_chat_id": r.ChatID, "provider_id": r.ProviderID})
		}
		for _, r := range legacyRows(chat) {
			insert(t, activity, r.table, r.cols)
		}
		journal := filepath.Join(h.Root(), "chats", chat.ChatID, legacydb.PromptsDir)
		require.NoError(t, os.MkdirAll(journal, 0o700))
		for _, p := range chat.Prompts {
			raw, err := json.Marshal(p)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(journal, p.RequestID+".json"), raw, 0o600))
		}
	}
	require.NoError(t, runner.Close())
	require.NoError(t, activity.Close())
}

func legacyRows(chat legacychat.Chat) (
	out []legacyRow,
) {
	key := func(id string) string { return chat.ChatID + "\x00" + id }
	for _, r := range chat.Turns {
		out = append(out, legacyRow{"agent_turns", map[string]any{
			"key": key(r.ID), "id": r.ID, "chat_id": r.ChatID, "seq": r.Seq, "display_order": r.DisplayOrder,
			"item_index": r.ItemIndex, "role": r.Role, "provider_id": r.ProviderID, "runner_id": r.RunnerID,
			"session_id": r.SessionID, "text": r.Text, "effort": r.Effort, "status": r.Status, "diff": r.Diff,
			"plan": r.Plan, "started_at": r.StartedAt, "ended_at": r.EndedAt,
		}})
	}
	for _, r := range chat.Tools {
		out = append(out, legacyRow{"agent_tool_calls", map[string]any{
			"key": key(r.ID), "id": r.ID, "turn_id": r.TurnID, "chat_id": r.ChatID, "seq": r.Seq, "name": r.Name,
			"kind": r.Kind, "locations": r.Locations, "target": r.Target, "request_ref": r.RequestRef,
			"result_ref": r.ResultRef, "diff": r.Diff, "status": r.Status, "error": r.Error, "duration_ms": r.DurationMS,
			"subagent_id": r.SubagentID, "started_at": r.StartedAt, "ended_at": r.EndedAt,
		}})
	}
	for _, r := range chat.Subagents {
		out = append(out, legacyRow{"agent_subagents", map[string]any{
			"key": key(r.ID), "id": r.ID, "turn_id": r.TurnID, "chat_id": r.ChatID, "seq": r.Seq,
			"agent_type": r.AgentType, "started_at": r.StartedAt, "ended_at": r.EndedAt, "messages": r.Messages,
		}})
	}
	for _, r := range chat.Interruptions {
		out = append(out, legacyRow{"agent_interruptions", map[string]any{
			"key": key(r.ID), "id": r.ID, "turn_id": r.TurnID, "chat_id": r.ChatID, "seq": r.Seq,
			"display_order": r.DisplayOrder, "kind": r.Kind, "detail": r.Detail, "at": r.At, "resolved_at": r.ResolvedAt,
		}})
	}
	for _, r := range chat.Choices {
		out = append(out, legacyRow{"agent_choices", map[string]any{
			"key": key(r.ID), "id": r.ID, "turn_id": r.TurnID, "chat_id": r.ChatID, "seq": r.Seq, "kind": r.Kind,
			"prompt_id": r.PromptID, "tool_id": r.ToolID, "tool_name": r.ToolName, "title": r.Title,
			"question": r.Question, "mode": r.Mode, "multi": r.Multi, "options": r.Options, "questions": r.Questions,
			"schema": r.Schema, "at": r.At, "resolved_at": r.ResolvedAt, "resolution": r.Resolution,
			"auto_approved": false, "answered_option_ids": r.AnsweredOptionIDs,
		}})
	}
	return out
}

func cellValue(v any) (
	value any,
	present bool,
) {
	p, ok := v.(*time.Time)
	if !ok {
		return v, true
	}
	if p == nil {
		return nil, false
	}
	return *p, true
}

func insert(
	t *testing.T,
	db *sql.DB,
	table string,
	cols map[string]any,
) {
	t.Helper()
	names := make([]string, 0, len(cols))
	args := make([]any, 0, len(cols))
	for name, v := range cols {
		v, present := cellValue(v)
		if !present {
			continue
		}
		names, args = append(names, name), append(args, v)
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(names)), ", ")
	_, err := db.ExecContext(t.Context(),
		"INSERT INTO "+table+" ("+strings.Join(names, ", ")+") VALUES ("+marks+")", args...)
	require.NoError(t, err)
}

func Files(
	t *testing.T,
	dir string,
) (
	out map[string]string,
) {
	t.Helper()
	out = map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(
		path string,
		d fs.DirEntry,
		err error,
	) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out[path] = fmt.Sprintf("%s %d", info.ModTime(), info.Size())
		return nil
	}))
	return out
}

func Spoil(
	t *testing.T,
	h home.Home,
	db string,
	table string,
	column string,
	chatID string,
	value any,
) {
	t.Helper()
	conn := Writable(t, filepath.Join(h.Store(), db))
	_, err := conn.ExecContext(t.Context(), "UPDATE "+table+" SET "+column+" = ? WHERE rowid = "+
		"(SELECT min(rowid) FROM "+table+" WHERE chat_id = ?)", value, chatID)
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

const StepNumber = 6

func Boot(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	require.NoError(t, BootLogging(t, h, slog.Default()))
}

func BootLogging(
	t *testing.T,
	h home.Home,
	log *slog.Logger,
) error {
	t.Helper()
	cat, err := migrate.NewCatalog(migrate.Step{Number: StepNumber, Name: "chat-ledger", Phase: migrate.PreOpen, Plan: plan.Plan, Recurs: true})
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, migrate.Options{Version: "v-test", Log: log})
	require.NoError(t, err)
	err = sess.RunPreOpen(context.Background(), migrate.Impls{StepNumber: runpkg.Impl()})
	require.NoError(t, sess.Close())
	return err
}

func Capture(match func(slog.Record) bool) (
	*slog.Logger,
	*[]slog.Record,
) {
	var got []slog.Record
	return slog.New(recorder{match: match, got: &got}), &got
}

func Held(
	t *testing.T,
	h home.Home,
	chatID string,
) (
	rows []ledger.Row,
) {
	t.Helper()
	require.NoError(t, runpkg.WithStore(t.Context(), h, func(s *ledgerstore.Store) (err error) {
		rows, err = s.Read(context.Background(), chatID, 0, 0)
		return err
	}))
	return rows
}

func AppendTo(
	t *testing.T,
	h home.Home,
	chatID string,
	rows ...ledger.Row,
) {
	t.Helper()
	require.NoError(t, runpkg.WithStore(t.Context(), h, func(s *ledgerstore.Store) error {
		_, _, err := s.Append(context.Background(), chatID, rows...)
		return err
	}))
}
