package read

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/table"
)

func dated(
	chat legacychat.Chat,
	written time.Time,
) legacychat.Chat {
	at := cmp.Or(legacychat.Oldest(chat), written)
	for i, c := range chat.Conversations {
		if legacychat.UndatedConversation(c) {
			chat.Conversations[i].FirstSeenAt = at
		}
	}
	return chat
}

func modTime(path string) (
	time.Time,
	error,
) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("chatledger: read: %w", err)
	}
	return info.ModTime().UTC(), nil
}

func text(name string) table.Col { return table.Col{Name: name, Or: "''"} }

func number(name string) table.Col { return table.Col{Name: name, Or: "0"} }

func bare(name string) table.Col { return table.Col{Name: name} }

func added(c table.Col) table.Col { c.Later = true; return c }

func legacyTables() []table.Table {
	return []table.Table{
		{Db: legacydb.RunnerDB, Name: "agent_chat_conversations", Cols: []table.Col{
			text("chat_id"), text("provider_id"), text("session_id"), bare("first_seen_at"), added(bare("last_active_at")),
		}, Order: "first_seen_at, session_id", Scan: (*legacychat.Reader).Conversation},
		{Db: legacydb.ActivityDB, Name: "agent_turns", Cols: []table.Col{
			text("id"), bare("chat_id"), text("role"), text("provider_id"), text("runner_id"), text("session_id"),
			text("text"), text("effort"), added(text("status")), added(text("diff")), added(text("plan")), number("seq"),
			number("display_order"), number("item_index"), bare("started_at"), bare("ended_at"),
		}, Order: "seq, id", Scan: (*legacychat.Reader).Turn},
		{Db: legacydb.ActivityDB, Name: "agent_tool_calls", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("name"), added(text("kind")), added(text("locations")), text("target"),
			text("request_ref"), text("result_ref"), added(text("diff")), text("status"), text("error"), added(text("subagent_id")),
			number("seq"), number("duration_ms"), bare("started_at"), bare("ended_at"),
		}, Order: "seq, id", Scan: (*legacychat.Reader).Tool},
		{Db: legacydb.ActivityDB, Name: "agent_subagents", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("agent_type"), added(text("messages")), number("seq"),
			bare("started_at"), bare("ended_at"),
		}, Order: "seq, id", Scan: (*legacychat.Reader).Subagent},
		{Db: legacydb.ActivityDB, Name: "agent_interruptions", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("kind"), text("detail"), number("seq"),
			number("display_order"), bare("at"), bare("resolved_at"),
		}, Order: "seq, id", Scan: (*legacychat.Reader).Interruption},
		{Db: legacydb.ActivityDB, Name: "agent_choices", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("kind"), text("prompt_id"), text("tool_id"),
			text("tool_name"), text("title"), text("question"), text("mode"), text("options"), text("questions"),
			text("schema"), text("resolution"), added(text("answered_option_ids")), number("multi"), number("seq"),
			bare("at"), bare("resolved_at"),
		}, Order: "seq, id", Scan: (*legacychat.Reader).Choice},
	}
}
