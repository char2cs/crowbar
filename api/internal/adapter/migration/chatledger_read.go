package migration

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func dated(
	chat ChatledgerLegacyChat,
	written time.Time,
) ChatledgerLegacyChat {
	at := cmp.Or(oldest(chat), written)
	for i, c := range chat.Conversations {
		if undatedConversation(c) {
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

func (t chatledgerLegacyTable) selectList(has chatledgerColumnSet) string {
	exprs := make([]string, len(t.cols))
	for i, c := range t.cols {
		switch {
		case !has[c.name] && c.later:
			exprs[i] = cmp.Or(c.or, "NULL")
		case c.or == "":
			exprs[i] = c.name
		default:
			exprs[i] = "COALESCE(" + c.name + ", " + c.or + ")"
		}
	}
	return strings.Join(exprs, ", ")
}

func text(name string) chatledgerLegacyCol   { return chatledgerLegacyCol{name: name, or: "''"} }
func number(name string) chatledgerLegacyCol { return chatledgerLegacyCol{name: name, or: "0"} }
func bare(name string) chatledgerLegacyCol   { return chatledgerLegacyCol{name: name} }

func added(c chatledgerLegacyCol) chatledgerLegacyCol { c.later = true; return c }

func legacyTables() []chatledgerLegacyTable {
	return []chatledgerLegacyTable{
		{RunnerDB, "agent_chat_conversations", []chatledgerLegacyCol{
			text("chat_id"), text("provider_id"), text("session_id"), bare("first_seen_at"), added(bare("last_active_at")),
		}, "first_seen_at, session_id", (*chatledgerReader).conversation},
		{ActivityDB, "agent_turns", []chatledgerLegacyCol{
			text("id"), bare("chat_id"), text("role"), text("provider_id"), text("runner_id"), text("session_id"),
			text("text"), text("effort"), added(text("status")), added(text("diff")), added(text("plan")), number("seq"),
			number("display_order"), number("item_index"), bare("started_at"), bare("ended_at"),
		}, "seq, id", (*chatledgerReader).turn},
		{ActivityDB, "agent_tool_calls", []chatledgerLegacyCol{
			text("id"), text("turn_id"), bare("chat_id"), text("name"), added(text("kind")), added(text("locations")), text("target"),
			text("request_ref"), text("result_ref"), added(text("diff")), text("status"), text("error"), added(text("subagent_id")),
			number("seq"), number("duration_ms"), bare("started_at"), bare("ended_at"),
		}, "seq, id", (*chatledgerReader).tool},
		{ActivityDB, "agent_subagents", []chatledgerLegacyCol{
			text("id"), text("turn_id"), bare("chat_id"), text("agent_type"), added(text("messages")), number("seq"),
			bare("started_at"), bare("ended_at"),
		}, "seq, id", (*chatledgerReader).subagent},
		{ActivityDB, "agent_interruptions", []chatledgerLegacyCol{
			text("id"), text("turn_id"), bare("chat_id"), text("kind"), text("detail"), number("seq"),
			number("display_order"), bare("at"), bare("resolved_at"),
		}, "seq, id", (*chatledgerReader).interruption},
		{ActivityDB, "agent_choices", []chatledgerLegacyCol{
			text("id"), text("turn_id"), bare("chat_id"), text("kind"), text("prompt_id"), text("tool_id"),
			text("tool_name"), text("title"), text("question"), text("mode"), text("options"), text("questions"),
			text("schema"), text("resolution"), added(text("answered_option_ids")), number("multi"), number("seq"),
			bare("at"), bare("resolved_at"),
		}, "seq, id", (*chatledgerReader).choice},
	}
}

func (r *chatledgerReader) chat(id string) *ChatledgerLegacyChat {
	c, ok := r.chats[id]
	if !ok {
		c = &ChatledgerLegacyChat{ChatID: id}
		r.chats[id] = c
	}
	return c
}

func (r *chatledgerReader) conversation(rows *sql.Rows) error {
	c, err := scanCells(rows, conversationCellCount)
	if err != nil {
		return err
	}
	v := ChatledgerLegacyConversation{ChatID: c.str(), ProviderID: c.str(), SessionID: c.str()}
	v.FirstSeenAt, v.LastActiveAt = c.time("first_seen_at"), c.time("last_active_at")
	chat := r.chat(v.ChatID)
	chat.Conversations = append(chat.Conversations, v)
	if c.err != nil {
		chat.Partial = append(chat.Partial, clip(fmt.Sprintf("agent_chat_conversations %s: %v", v.SessionID, c.err), reasonBytes))
	}
	return nil
}

func (r *chatledgerReader) turn(rows *sql.Rows) error {
	c, err := scanCells(rows, turnCellCount)
	if err != nil {
		return err
	}
	t := ChatledgerLegacyTurn{
		ID: c.str(), ChatID: c.str(), Role: c.str(), ProviderID: c.str(), RunnerID: c.str(), SessionID: c.str(),
		Text: c.str(), Effort: c.str(), Status: c.str(), Diff: c.str(), Plan: c.str(),
		Seq: c.int("seq"), DisplayOrder: c.int("display_order"), ItemIndex: int(c.int("item_index")),
		StartedAt: c.time("started_at"), EndedAt: c.optTime("ended_at"),
	}
	r.add(t.ChatID, "agent_turns "+t.ID, c.err, func(chat *ChatledgerLegacyChat) { chat.Turns = append(chat.Turns, t) })
	return nil
}

func (r *chatledgerReader) tool(rows *sql.Rows) error {
	c, err := scanCells(rows, toolCellCount)
	if err != nil {
		return err
	}
	t := ChatledgerLegacyTool{
		ID: c.str(), TurnID: c.str(), ChatID: c.str(), Name: c.str(), Kind: c.str(), Locations: c.str(),
		Target: c.str(), RequestRef: c.str(), ResultRef: c.str(), Diff: c.str(), Status: c.str(), Error: c.str(),
		SubagentID: c.str(), Seq: c.int("seq"), DurationMS: int(c.int("duration_ms")),
		StartedAt: c.time("started_at"), EndedAt: c.optTime("ended_at"),
	}
	r.add(t.ChatID, "agent_tool_calls "+t.ID, c.err, func(chat *ChatledgerLegacyChat) { chat.Tools = append(chat.Tools, t) })
	return nil
}

func (r *chatledgerReader) subagent(rows *sql.Rows) error {
	c, err := scanCells(rows, subagentCellCount)
	if err != nil {
		return err
	}
	s := ChatledgerLegacySubagent{
		ID: c.str(), TurnID: c.str(), ChatID: c.str(), AgentType: c.str(), Messages: c.str(),
		Seq: c.int("seq"), StartedAt: c.time("started_at"), EndedAt: c.optTime("ended_at"),
	}
	r.add(s.ChatID, "agent_subagents "+s.ID, c.err, func(chat *ChatledgerLegacyChat) { chat.Subagents = append(chat.Subagents, s) })
	return nil
}

func (r *chatledgerReader) interruption(rows *sql.Rows) error {
	c, err := scanCells(rows, interruptionCellCount)
	if err != nil {
		return err
	}
	i := ChatledgerLegacyInterruption{
		ID: c.str(), TurnID: c.str(), ChatID: c.str(), Kind: c.str(), Detail: c.str(),
		Seq: c.int("seq"), DisplayOrder: c.int("display_order"), At: c.time("at"), ResolvedAt: c.optTime("resolved_at"),
	}
	r.add(i.ChatID, "agent_interruptions "+i.ID, c.err, func(chat *ChatledgerLegacyChat) {
		chat.Interruptions = append(chat.Interruptions, i)
	})
	return nil
}

func (r *chatledgerReader) choice(rows *sql.Rows) error {
	c, err := scanCells(rows, choiceCellCount)
	if err != nil {
		return err
	}
	ch := ChatledgerLegacyChoice{
		ID: c.str(), TurnID: c.str(), ChatID: c.str(), Kind: c.str(), PromptID: c.str(), ToolID: c.str(),
		ToolName: c.str(), Title: c.str(), Question: c.str(), Mode: c.str(), Options: c.str(), Questions: c.str(),
		Schema: c.str(), Resolution: c.str(), AnsweredOptionIDs: c.str(), Multi: c.flag("multi"),
		Seq: c.int("seq"), At: c.time("at"), ResolvedAt: c.optTime("resolved_at"),
	}
	r.add(ch.ChatID, "agent_choices "+ch.ID, c.err, func(chat *ChatledgerLegacyChat) { chat.Choices = append(chat.Choices, ch) })
	return nil
}

func (r *chatledgerReader) add(
	chatID string,
	row string,
	err error,
	keep func(*ChatledgerLegacyChat),
) {
	chat := r.chat(chatID)
	if err != nil {
		chat.Unreadable = append(chat.Unreadable, clip(fmt.Sprintf("%s: %v", row, err), reasonBytes))
		return
	}
	keep(chat)
}

func (r *chatledgerReader) journal(
	chatsDir string,
	chatID string,
) error {
	journal := filepath.Join(chatsDir, chatID, PromptsDir)
	files, err := readDir(journal)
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

func (r *chatledgerReader) prompt(
	chatID string,
	path string,
) {
	chat := r.chat(chatID)
	raw, err := os.ReadFile(filepath.Clean(path))
	var p ChatledgerLegacyPrompt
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
		a ChatledgerLegacyPrompt,
		b ChatledgerLegacyPrompt,
	) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.RequestID, b.RequestID))
	})
}

func readDir(dir string) (
	[]os.DirEntry,
	error,
) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("chatledger: read %s: %w", dir, err)
	}
	return entries, nil
}

const (
	valueBytes  = 80
	reasonBytes = 320
)

func clip(
	s string,
	n int,
) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return fmt.Sprintf("%s…(%d bytes)", s[:cut], len(s))
}

func scanCells(
	rows *sql.Rows,
	n int,
) (
	c *chatledgerCells,
	err error,
) {
	c = &chatledgerCells{vals: make([]sql.NullString, n)}
	dest := make([]any, n)
	for i := range c.vals {
		dest[i] = &c.vals[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}
	return c, nil
}

func (c *chatledgerCells) take() sql.NullString {
	v := c.vals[c.next]
	c.next++
	return v
}

func (c *chatledgerCells) str() string { return c.take().String }

func (c *chatledgerCells) fail(
	column string,
	value string,
	want string,
) {
	if c.err == nil {
		c.err = fmt.Errorf("%s %q: not %s", column, clip(value, valueBytes), want)
	}
}

func (c *chatledgerCells) int(column string) int64 {
	v := c.take()
	n, err := strconv.ParseInt(v.String, 10, 64)
	if err != nil {
		c.fail(column, v.String, "an integer")
	}
	return n
}

func (c *chatledgerCells) flag(column string) bool {
	v := c.take()
	b, err := strconv.ParseBool(v.String)
	if err != nil {
		c.fail(column, v.String, "a boolean")
	}
	return b
}

func (c *chatledgerCells) optTime(column string) *time.Time {
	v := c.take()
	if !v.Valid {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, v.String)
	if err != nil {
		c.fail(column, v.String, "an RFC 3339 time")
		return nil
	}
	t = t.UTC()
	return &t
}

func (c *chatledgerCells) time(column string) time.Time {
	if t := c.optTime(column); t != nil {
		return *t
	}
	return time.Time{}
}
