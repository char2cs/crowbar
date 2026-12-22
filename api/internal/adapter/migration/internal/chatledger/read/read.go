package read

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/table"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
)

func dated(
	record chat.Chat,
	written time.Time,
) chat.Chat {
	at := cmp.Or(chat.Oldest(record), written)
	for i, c := range record.Conversations {
		if chat.UndatedConversation(c) {
			record.Conversations[i].FirstSeenAt = at
		}
	}
	return record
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
		{Db: chatdb.RunnerDB, Name: "agent_chat_conversations", Cols: []table.Col{
			text("chat_id"), text("provider_id"), text("session_id"), bare("first_seen_at"), added(bare("last_active_at")),
		}, Order: "first_seen_at, session_id", Scan: (*chat.Reader).Conversation},
		{Db: chatdb.ActivityDB, Name: "agent_turns", Cols: []table.Col{
			text("id"), bare("chat_id"), text("role"), text("provider_id"), text("runner_id"), text("session_id"),
			text("text"), text("effort"), added(text("status")), added(text("diff")), added(text("plan")), number("seq"),
			number("display_order"), number("item_index"), bare("started_at"), bare("ended_at"),
		}, Order: "seq, id", Scan: (*chat.Reader).Turn},
		{Db: chatdb.ActivityDB, Name: "agent_tool_calls", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("name"), added(text("kind")), added(text("locations")), text("target"),
			text("request_ref"), text("result_ref"), added(text("diff")), text("status"), text("error"), added(text("subagent_id")),
			number("seq"), number("duration_ms"), bare("started_at"), bare("ended_at"),
		}, Order: "seq, id", Scan: (*chat.Reader).Tool},
		{Db: chatdb.ActivityDB, Name: "agent_subagents", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("agent_type"), added(text("messages")), number("seq"),
			bare("started_at"), bare("ended_at"),
		}, Order: "seq, id", Scan: (*chat.Reader).Subagent},
		{Db: chatdb.ActivityDB, Name: "agent_interruptions", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("kind"), text("detail"), number("seq"),
			number("display_order"), bare("at"), bare("resolved_at"),
		}, Order: "seq, id", Scan: (*chat.Reader).Interruption},
		{Db: chatdb.ActivityDB, Name: "agent_choices", Cols: []table.Col{
			text("id"), text("turn_id"), bare("chat_id"), text("kind"), text("prompt_id"), text("tool_id"),
			text("tool_name"), text("title"), text("question"), text("mode"), text("options"), text("questions"),
			text("schema"), text("resolution"), added(text("answered_option_ids")), number("multi"), number("seq"),
			bare("at"), bare("resolved_at"),
		}, Order: "seq, id", Scan: (*chat.Reader).Choice},
	}
}

func newReader() *chat.Reader {
	return &chat.Reader{Chats: map[string]*chat.Chat{}, Value: clipValue, Reason: clipReason}
}

func clipValue(
	s string,
) string {
	return chatimport.Clip(s, chatimport.ValueBytes)
}

func clipReason(
	s string,
) string {
	return chatimport.Clip(s, chatimport.ReasonBytes)
}
