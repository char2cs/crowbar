package fixture

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	glebarez "github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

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

type legacyRow struct {
	table string
	cols  map[string]any
}
