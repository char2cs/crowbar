package convert

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerplan "github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleHarness   = "harness"
	RoleNotice    = "notice"
)

func (c *chatledgerConversion) turns(in legacychat.Chat) {
	rows := slices.Clone(in.Turns)
	slices.SortStableFunc(rows, func(
		a turn.Turn,
		b turn.Turn,
	) int {
		return cmp.Or(cmp.Compare(a.DisplayOrder, b.DisplayOrder), cmp.Compare(a.ItemIndex, b.ItemIndex), cmp.Compare(a.Seq, b.Seq))
	})
	c.byID = map[string]*group.Group{}
	var g *group.Group
	for i := range rows {
		row := &rows[i]
		switch row.Role {
		case RoleUser, RoleHarness:
			g = c.open(row)
		case RoleAssistant:
			g = c.reply(g, row)
		case RoleNotice:
			c.notice(g, row)
		default:
			c.skipf("turn %s: unknown role %q", row.ID, row.Role)
			continue
		}
		if row.ID != "" && g != nil {
			c.byID[row.ID] = g
		}
	}
	c.inferEnds(in.Interruptions)
	var floor time.Time
	for _, g := range c.groups {
		floor = c.restate(g, in.Prompts, floor)
	}
}

func (c *chatledgerConversion) reply(
	g *group.Group,
	row *turn.Turn,
) *group.Group {
	if g == nil {
		g = c.open(row)
	}
	g.Replies = append(g.Replies, *row)
	return g
}

func (c *chatledgerConversion) open(head *turn.Turn) (g *group.Group) {
	g = &group.Group{Id: TurnID(c.chatID, cmp.Or(head.ID, fmt.Sprintf("seq-%d", head.Seq))), Head: head, RunnerID: head.RunnerID, Provider: head.ProviderID}
	c.groups = append(c.groups, g)
	return g
}

func (c *chatledgerConversion) notice(
	g *group.Group,
	row *turn.Turn,
) {
	if g == nil {
		c.emit(ruleMarker, row.StartedAt, row.Seq, ledgerrow.KindMarker, "", "",
			ledgermarker.Marker{Kind: ledgermarker.Notification, Detail: row.Text})
		return
	}
	g.Notice = row
}

func (c *chatledgerConversion) inferEnds(interruptions []turn.Interruption) {
	for i, in := range interruptions {
		if in.Kind != group.KindInferred {
			continue
		}
		g := c.turnOf(in.TurnID, in.At)
		if !g.NeedsEnd() {
			continue
		}
		g.Inferred = &interruptions[i]
	}
}

func (c *chatledgerConversion) restate(
	g *group.Group,
	prompts []dialogue.Prompt,
	floor time.Time,
) time.Time {
	g.Provider = cmp.Or(g.Provider, firstProvider(g.Replies))
	g.RunnerID = cmp.Or(g.RunnerID, firstRunner(g.Replies))
	g.Start = legacychat.Latest(g.Head.StartedAt, floor)
	head := g.Head
	if head.Role != RoleAssistant {
		c.emit(ruleTurnStart, g.Start, head.Seq, ledgerrow.KindUserMessage, g.Id, "", userMessage(head, prompts))
	}
	started := ledgerturn.Started{
		RunnerID: g.RunnerID, Provider: g.Provider, SessionID: c.sessionOf(g.Provider, head.SessionID),
	}
	if m := userMessage(head, prompts); m.Origin == ledgerprompt.OriginCrowbar {
		started.RequestID = m.RequestID
	}
	c.emit(ruleTurnStart, g.Start, head.Seq, ledgerrow.KindTurnStarted, g.Id, "", started)
	g.End = g.Start
	for _, r := range g.Replies {
		at := legacychat.Latest(r.StartedAt, g.Start)
		c.emit(ruleText, at, r.Seq, ledgerrow.KindAssistantText, g.Id, "",
			ledgermessage.AssistantText{MessageID: cmp.Or(r.ID, fmt.Sprintf("seq-%d", r.Seq)), Index: ledgermessage.IndexComplete, Final: true, Text: r.Text})
		g.End = legacychat.Latest(g.End, at, endOf(r))
	}
	if g.Notice != nil {
		g.End = legacychat.Latest(g.End, g.Notice.StartedAt)
	}
	if g.Inferred != nil {
		g.End = legacychat.Latest(g.End, g.Inferred.At)
	}
	c.restatePlan(g)
	kind, body := g.Ending()
	c.emit(ruleTurnEnd, g.End, 0, kind, g.Id, "", body)
	return g.End.Add(time.Microsecond)
}

func userMessage(
	head *turn.Turn,
	prompts []dialogue.Prompt,
) (m ledgerprompt.UserMessage) {
	m = ledgerprompt.UserMessage{Text: head.Text, Origin: ledgerprompt.OriginProvider}
	switch {
	case head.Role == RoleHarness:
		m.Origin = ledgerprompt.OriginHarness
	case slices.ContainsFunc(prompts, func(p dialogue.Prompt) bool { return p.RequestID == head.ID }):
		m.Origin, m.RequestID = ledgerprompt.OriginCrowbar, head.ID
	}
	return m
}

func (c *chatledgerConversion) restatePlan(g *group.Group) {
	var raw string
	for _, r := range g.Replies {
		raw = cmp.Or(r.Plan, raw)
	}
	if raw == "" || raw == "null" {
		return
	}
	var steps []struct {
		Text   string `json:"text"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(raw), &steps); err != nil {
		c.skipf("turn %s: plan unreadable: %v", g.Head.ID, err)
		return
	}
	items := make([]ledgerplan.Item, 0, len(steps))
	for _, s := range steps {
		items = append(items, ledgerplan.Item{Text: s.Text, Status: s.Status})
	}
	c.emit(rulePlan, g.End, 0, ledgerrow.KindPlan, g.Id, "", ledgerplan.Plan{Op: ledgerplan.Replace, Items: items})
}

func endOf(r turn.Turn) time.Time {
	if r.EndedAt != nil {
		return *r.EndedAt
	}
	return r.StartedAt
}

func firstProvider(rows []turn.Turn) string {
	for _, r := range rows {
		if r.ProviderID != "" {
			return r.ProviderID
		}
	}
	return ""
}

func firstRunner(rows []turn.Turn) string {
	for _, r := range rows {
		if r.RunnerID != "" {
			return r.RunnerID
		}
	}
	return ""
}
