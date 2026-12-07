package migration

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	roleUser      = "user"
	roleAssistant = "assistant"
	roleHarness   = "harness"
	roleNotice    = "notice"

	statusFailed      = "failed"
	statusInterrupted = "interrupted"
	statusAbandoned   = "abandoned"

	kindInferred = "inferred"
	reasonNotice = "notice"
)

func (c *chatledgerConversion) turns(in ChatledgerLegacyChat) {
	rows := slices.Clone(in.Turns)
	slices.SortStableFunc(rows, func(
		a ChatledgerLegacyTurn,
		b ChatledgerLegacyTurn,
	) int {
		return cmp.Or(cmp.Compare(a.DisplayOrder, b.DisplayOrder), cmp.Compare(a.ItemIndex, b.ItemIndex), cmp.Compare(a.Seq, b.Seq))
	})
	c.byID = map[string]*chatledgerGroup{}
	var g *chatledgerGroup
	for i := range rows {
		row := &rows[i]
		switch row.Role {
		case roleUser, roleHarness:
			g = c.open(row)
		case roleAssistant:
			g = c.reply(g, row)
		case roleNotice:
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
	g *chatledgerGroup,
	row *ChatledgerLegacyTurn,
) *chatledgerGroup {
	if g == nil {
		g = c.open(row)
	}
	g.replies = append(g.replies, *row)
	return g
}

func (c *chatledgerConversion) open(head *ChatledgerLegacyTurn) (g *chatledgerGroup) {
	g = &chatledgerGroup{id: turnID(c.chatID, cmp.Or(head.ID, fmt.Sprintf("seq-%d", head.Seq))), head: head, runnerID: head.RunnerID, provider: head.ProviderID}
	c.groups = append(c.groups, g)
	return g
}

func (c *chatledgerConversion) notice(
	g *chatledgerGroup,
	row *ChatledgerLegacyTurn,
) {
	if g == nil {
		c.emit(ruleMarker, row.StartedAt, row.Seq, ledger.KindMarker, "", "",
			ledger.Marker{Kind: ledger.MarkerNotification, Detail: row.Text})
		return
	}
	g.notice = row
}

func (c *chatledgerConversion) inferEnds(interruptions []ChatledgerLegacyInterruption) {
	for i, in := range interruptions {
		if in.Kind != kindInferred {
			continue
		}
		g := c.turnOf(in.TurnID, in.At)
		if !g.needsEnd() {
			continue
		}
		g.inferred = &interruptions[i]
	}
}

func (g *chatledgerGroup) needsEnd() bool {
	return g != nil && g.inferred == nil && !g.ended()
}

func (g *chatledgerGroup) ended() bool {
	if g.notice != nil {
		return true
	}
	if len(g.replies) == 0 {
		return false
	}
	last := g.replies[len(g.replies)-1]
	return last.EndedAt != nil || slices.Contains([]string{statusFailed, statusInterrupted, statusAbandoned}, last.Status)
}

func (c *chatledgerConversion) restate(
	g *chatledgerGroup,
	prompts []ChatledgerLegacyPrompt,
	floor time.Time,
) time.Time {
	g.provider = cmp.Or(g.provider, firstProvider(g.replies))
	g.runnerID = cmp.Or(g.runnerID, firstRunner(g.replies))
	g.start = latest(g.head.StartedAt, floor)
	head := g.head
	if head.Role != roleAssistant {
		c.emit(ruleTurnStart, g.start, head.Seq, ledger.KindUserMessage, g.id, "", userMessage(head, prompts))
	}
	started := ledger.TurnStarted{
		RunnerID: g.runnerID, Provider: g.provider, SessionID: c.sessionOf(g.provider, head.SessionID),
	}
	if m := userMessage(head, prompts); m.Origin == ledger.OriginCrowbar {
		started.RequestID = m.RequestID
	}
	c.emit(ruleTurnStart, g.start, head.Seq, ledger.KindTurnStarted, g.id, "", started)
	g.end = g.start
	for _, r := range g.replies {
		at := latest(r.StartedAt, g.start)
		c.emit(ruleText, at, r.Seq, ledger.KindAssistantText, g.id, "",
			ledger.AssistantText{MessageID: cmp.Or(r.ID, fmt.Sprintf("seq-%d", r.Seq)), Index: ledger.IndexComplete, Final: true, Text: r.Text})
		g.end = latest(g.end, at, endOf(r))
	}
	if g.notice != nil {
		g.end = latest(g.end, g.notice.StartedAt)
	}
	if g.inferred != nil {
		g.end = latest(g.end, g.inferred.At)
	}
	c.restatePlan(g)
	kind, body := g.ending()
	c.emit(ruleTurnEnd, g.end, 0, kind, g.id, "", body)
	return g.end.Add(time.Microsecond)
}

func userMessage(
	head *ChatledgerLegacyTurn,
	prompts []ChatledgerLegacyPrompt,
) (m ledger.UserMessage) {
	m = ledger.UserMessage{Text: head.Text, Origin: ledger.OriginProvider}
	switch {
	case head.Role == roleHarness:
		m.Origin = ledger.OriginHarness
	case slices.ContainsFunc(prompts, func(p ChatledgerLegacyPrompt) bool { return p.RequestID == head.ID }):
		m.Origin, m.RequestID = ledger.OriginCrowbar, head.ID
	}
	return m
}

func (c *chatledgerConversion) restatePlan(g *chatledgerGroup) {
	var raw string
	for _, r := range g.replies {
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
		c.skipf("turn %s: plan unreadable: %v", g.head.ID, err)
		return
	}
	items := make([]ledger.PlanItem, 0, len(steps))
	for _, s := range steps {
		items = append(items, ledger.PlanItem{Text: s.Text, Status: s.Status})
	}
	c.emit(rulePlan, g.end, 0, ledger.KindPlan, g.id, "", ledger.Plan{Op: ledger.PlanReplace, Items: items})
}

func (g *chatledgerGroup) ending() (
	ledger.Kind,
	any,
) {
	if g.notice != nil {
		return ledger.KindTurnFailed, ledger.TurnFailed{Reason: reasonNotice, Detail: g.notice.Text}
	}
	interrupted := func(reason string) (
		ledger.Kind,
		any,
	) {
		return ledger.KindTurnEnded, ledger.TurnEnded{Status: string(ledger.TurnStatusInterrupted), Reason: reason, RunnerID: g.runnerID}
	}
	if g.inferred != nil {
		return interrupted(kindInferred)
	}
	if !g.ended() {
		return interrupted(ledger.ReasonDaemonRestart)
	}
	last := g.replies[len(g.replies)-1]
	switch last.Status {
	case statusFailed:
		return ledger.KindTurnFailed, ledger.TurnFailed{Reason: statusFailed}
	case statusInterrupted, statusAbandoned:
		return interrupted(last.Status)
	}
	return ledger.KindTurnEnded, ledger.TurnEnded{
		Status: string(ledger.TurnStatusDone), RunnerID: g.runnerID, Effort: last.Effort, Diff: last.Diff,
	}
}

func endOf(r ChatledgerLegacyTurn) time.Time {
	if r.EndedAt != nil {
		return *r.EndedAt
	}
	return r.StartedAt
}

func firstProvider(rows []ChatledgerLegacyTurn) string {
	for _, r := range rows {
		if r.ProviderID != "" {
			return r.ProviderID
		}
	}
	return ""
}

func firstRunner(rows []ChatledgerLegacyTurn) string {
	for _, r := range rows {
		if r.RunnerID != "" {
			return r.RunnerID
		}
	}
	return ""
}
