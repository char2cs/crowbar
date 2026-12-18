package legacychat

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/cells"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	turnpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
)

func (r *Reader) Chat(id string) *Chat {
	c, ok := r.Chats[id]
	if !ok {
		c = &Chat{ChatID: id}
		r.Chats[id] = c
	}
	return c
}

func (r *Reader) Conversation(rows *sql.Rows) error {
	c, err := cells.ScanCells(rows, cells.ConversationCellCount)
	if err != nil {
		return err
	}
	v := dialogue.Conversation{ChatID: c.Str(), ProviderID: c.Str(), SessionID: c.Str()}
	v.FirstSeenAt, v.LastActiveAt = c.Time("first_seen_at"), c.Time("last_active_at")
	chat := r.Chat(v.ChatID)
	chat.Conversations = append(chat.Conversations, v)
	if c.Err != nil {
		chat.Partial = append(chat.Partial, output.Clip(fmt.Sprintf("agent_chat_conversations %s: %v", v.SessionID, c.Err), output.ReasonBytes))
	}
	return nil
}

func (r *Reader) Turn(rows *sql.Rows) error {
	c, err := cells.ScanCells(rows, cells.TurnCellCount)
	if err != nil {
		return err
	}
	t := turnpkg.Turn{
		ID: c.Str(), ChatID: c.Str(), Role: c.Str(), ProviderID: c.Str(), RunnerID: c.Str(), SessionID: c.Str(),
		Text: c.Str(), Effort: c.Str(), Status: c.Str(), Diff: c.Str(), Plan: c.Str(),
		Seq: c.Int("seq"), DisplayOrder: c.Int("display_order"), ItemIndex: int(c.Int("item_index")),
		StartedAt: c.Time("started_at"), EndedAt: c.OptTime("ended_at"),
	}
	r.add(t.ChatID, "agent_turns "+t.ID, c.Err, func(chat *Chat) { chat.Turns = append(chat.Turns, t) })
	return nil
}

func (r *Reader) Tool(rows *sql.Rows) error {
	c, err := cells.ScanCells(rows, cells.ToolCellCount)
	if err != nil {
		return err
	}
	t := turnpkg.Tool{
		ID: c.Str(), TurnID: c.Str(), ChatID: c.Str(), Name: c.Str(), Kind: c.Str(), Locations: c.Str(),
		Target: c.Str(), RequestRef: c.Str(), ResultRef: c.Str(), Diff: c.Str(), Status: c.Str(), Error: c.Str(),
		SubagentID: c.Str(), Seq: c.Int("seq"), DurationMS: int(c.Int("duration_ms")),
		StartedAt: c.Time("started_at"), EndedAt: c.OptTime("ended_at"),
	}
	r.add(t.ChatID, "agent_tool_calls "+t.ID, c.Err, func(chat *Chat) { chat.Tools = append(chat.Tools, t) })
	return nil
}

func (r *Reader) Subagent(rows *sql.Rows) error {
	c, err := cells.ScanCells(rows, cells.SubagentCellCount)
	if err != nil {
		return err
	}
	s := turnpkg.Subagent{
		ID: c.Str(), TurnID: c.Str(), ChatID: c.Str(), AgentType: c.Str(), Messages: c.Str(),
		Seq: c.Int("seq"), StartedAt: c.Time("started_at"), EndedAt: c.OptTime("ended_at"),
	}
	r.add(s.ChatID, "agent_subagents "+s.ID, c.Err, func(chat *Chat) { chat.Subagents = append(chat.Subagents, s) })
	return nil
}

func (r *Reader) Interruption(rows *sql.Rows) error {
	c, err := cells.ScanCells(rows, cells.InterruptionCellCount)
	if err != nil {
		return err
	}
	i := turnpkg.Interruption{
		ID: c.Str(), TurnID: c.Str(), ChatID: c.Str(), Kind: c.Str(), Detail: c.Str(),
		Seq: c.Int("seq"), DisplayOrder: c.Int("display_order"), At: c.Time("at"), ResolvedAt: c.OptTime("resolved_at"),
	}
	r.add(i.ChatID, "agent_interruptions "+i.ID, c.Err, func(chat *Chat) {
		chat.Interruptions = append(chat.Interruptions, i)
	})
	return nil
}

func (r *Reader) Choice(rows *sql.Rows) error {
	c, err := cells.ScanCells(rows, cells.ChoiceCellCount)
	if err != nil {
		return err
	}
	ch := dialogue.Choice{
		ID: c.Str(), TurnID: c.Str(), ChatID: c.Str(), Kind: c.Str(), PromptID: c.Str(), ToolID: c.Str(),
		ToolName: c.Str(), Title: c.Str(), Question: c.Str(), Mode: c.Str(), Options: c.Str(), Questions: c.Str(),
		Schema: c.Str(), Resolution: c.Str(), AnsweredOptionIDs: c.Str(), Multi: c.Flag("multi"),
		Seq: c.Int("seq"), At: c.Time("at"), ResolvedAt: c.OptTime("resolved_at"),
	}
	r.add(ch.ChatID, "agent_choices "+ch.ID, c.Err, func(chat *Chat) { chat.Choices = append(chat.Choices, ch) })
	return nil
}

func (r *Reader) add(
	chatID string,
	row string,
	err error,
	keep func(*Chat),
) {
	chat := r.Chat(chatID)
	if err != nil {
		chat.Unreadable = append(chat.Unreadable, output.Clip(fmt.Sprintf("%s: %v", row, err), output.ReasonBytes))
		return
	}
	keep(chat)
}

func (r *Reader) Journal(
	chatsDir string,
	chatID string,
) error {
	journal := filepath.Join(chatsDir, chatID, legacydb.PromptsDir)
	files, err := legacydb.ReadDir(journal)
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.Type().IsRegular() && filepath.Ext(f.Name()) == ".json" {
			r.prompt(chatID, filepath.Join(journal, f.Name()))
		}
	}
	return nil
}

func (r *Reader) prompt(
	chatID string,
	path string,
) {
	chat := r.Chat(chatID)
	raw, err := os.ReadFile(filepath.Clean(path))
	var p dialogue.Prompt
	if err == nil {
		err = json.Unmarshal(raw, &p)
	}
	if err == nil && p.RequestID == "" {
		err = errors.New("no request id")
	}
	if err != nil {
		chat.Unreadable = append(chat.Unreadable, fmt.Sprintf("prompt %s: unreadable: %v", filepath.Base(path), err))
		return
	}
	p.CreatedAt, p.UpdatedAt = p.CreatedAt.UTC(), p.UpdatedAt.UTC()
	chat.Prompts = append(chat.Prompts, p)
	slices.SortFunc(chat.Prompts, func(
		a dialogue.Prompt,
		b dialogue.Prompt,
	) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.RequestID, b.RequestID))
	})
}

type Reader struct {
	Chats map[string]*Chat
}
