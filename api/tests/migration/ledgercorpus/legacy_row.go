package ledgercorpus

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

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"
)

const (
	ownerDirMode  os.FileMode = 0o700
	ownerFileMode os.FileMode = 0o600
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

func Records(in chat.Chat) int64 {
	return int64(len(in.Conversations) + len(in.Turns) + len(in.Tools) + len(in.Subagents) +
		len(in.Interruptions) + len(in.Choices) + len(in.Prompts) + len(in.Unreadable))
}

func WriteLegacy(
	t *testing.T,
	h home.Home,
	chats ...chat.Chat,
) {
	t.Helper()
	runner := Writable(t, filepath.Join(viewhome.StoreDir(t, h), chatdb.RunnerDB), chatdb.ConversationsDDL, chatdb.RunnersDDL)
	activity := Writable(t, filepath.Join(h.Store(), chatdb.ActivityDB), chatdb.TurnsDDL, chatdb.ToolCallsDDL, chatdb.SubagentsDDL, chatdb.InterruptionsDDL, chatdb.ChoicesDDL)
	for _, written := range chats {
		for _, c := range written.Conversations {
			insert(t, runner, "agent_chat_conversations", map[string]any{
				"chat_id": c.ChatID, "session_id": c.SessionID, "provider_id": c.ProviderID,
				"first_seen_at": c.FirstSeenAt, "last_active_at": c.LastActiveAt,
			})
		}
		for _, r := range written.Runners {
			insert(t, runner, "agent_runners", map[string]any{"id": r.ID, "current_chat_id": r.ChatID, "provider_id": r.ProviderID})
		}
		for _, r := range legacyRows(written) {
			insert(t, activity, r.table, r.cols)
		}
		journal := filepath.Join(h.Root(), "chats", written.ChatID, chatdb.PromptsDir)
		require.NoError(t, os.MkdirAll(journal, ownerDirMode))
		for _, p := range written.Prompts {
			raw, err := json.Marshal(p)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(journal, p.RequestID+".json"), raw, ownerFileMode))
		}
	}
	require.NoError(t, runner.Close())
	require.NoError(t, activity.Close())
}

func legacyRows(in chat.Chat) (
	out []legacyRow,
) {
	key := func(id string) string { return in.ChatID + "\x00" + id }
	for _, r := range in.Turns {
		out = append(out, legacyRow{"agent_turns", map[string]any{
			"key": key(r.ID), "id": r.ID, "chat_id": r.ChatID, "seq": r.Seq, "display_order": r.DisplayOrder,
			"item_index": r.ItemIndex, "role": r.Role, "provider_id": r.ProviderID, "runner_id": r.RunnerID,
			"session_id": r.SessionID, "text": r.Text, "effort": r.Effort, "status": r.Status, "diff": r.Diff,
			"plan": r.Plan, "started_at": r.StartedAt, "ended_at": r.EndedAt,
		}})
	}
	for _, r := range in.Tools {
		out = append(out, legacyRow{"agent_tool_calls", map[string]any{
			"key": key(r.ID), "id": r.ID, "turn_id": r.TurnID, "chat_id": r.ChatID, "seq": r.Seq, "name": r.Name,
			"kind": r.Kind, "locations": r.Locations, "target": r.Target, "request_ref": r.RequestRef,
			"result_ref": r.ResultRef, "diff": r.Diff, "status": r.Status, "error": r.Error, "duration_ms": r.DurationMS,
			"subagent_id": r.SubagentID, "started_at": r.StartedAt, "ended_at": r.EndedAt,
		}})
	}
	for _, r := range in.Subagents {
		out = append(out, legacyRow{"agent_subagents", map[string]any{
			"key": key(r.ID), "id": r.ID, "turn_id": r.TurnID, "chat_id": r.ChatID, "seq": r.Seq,
			"agent_type": r.AgentType, "started_at": r.StartedAt, "ended_at": r.EndedAt, "messages": r.Messages,
		}})
	}
	for _, r := range in.Interruptions {
		out = append(out, legacyRow{"agent_interruptions", map[string]any{
			"key": key(r.ID), "id": r.ID, "turn_id": r.TurnID, "chat_id": r.ChatID, "seq": r.Seq,
			"display_order": r.DisplayOrder, "kind": r.Kind, "detail": r.Detail, "at": r.At, "resolved_at": r.ResolvedAt,
		}})
	}
	for _, r := range in.Choices {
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
		strings.Join([]string{"INSERT INTO ", table, " (", strings.Join(names, ", "), ") VALUES (", marks, ")"}, ""), args...)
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
	statement := []string{
		"UPDATE ", table, " SET ", column, " = ? WHERE rowid = ",
		"(SELECT min(rowid) FROM ", table, " WHERE chat_id = ?)",
	}
	_, err := conn.ExecContext(t.Context(), strings.Join(statement, ""), value, chatID)
	require.NoError(t, err)
	require.NoError(t, conn.Close())
}

type legacyRow struct {
	table string
	cols  map[string]any
}
