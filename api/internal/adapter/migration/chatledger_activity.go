package migration

import (
	"cmp"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	toolOK      = "ok"
	toolRunning = "running"
)

const openTurnPrefix = "open-"

const pendingTurnPrefix = "turn-"

func (c *chatledgerConversion) turnOf(
	legacyTurnID string,
	at time.Time,
) *chatledgerGroup {
	if g, ok := c.byID[legacyTurnID]; ok && legacyTurnID != "" {
		return g
	}
	if seq, ok := strings.CutPrefix(legacyTurnID, pendingTurnPrefix+c.chatID+"-"); ok {
		return c.pendingTurnOf(seq)
	}
	runnerID, ok := strings.CutPrefix(legacyTurnID, openTurnPrefix+c.chatID+"-")
	if !ok || runnerID == "" {
		return nil
	}
	return c.openTurnOf(runnerID, at)
}

func (c *chatledgerConversion) pendingTurnOf(seq string) *chatledgerGroup {
	n, err := strconv.ParseInt(seq, 10, 64)
	if err != nil {
		return nil
	}
	return c.runningAt(n)
}

func (c *chatledgerConversion) openTurnOf(
	runnerID string,
	at time.Time,
) (found *chatledgerGroup) {
	for _, g := range c.groups {
		if g.runnerID != runnerID && firstRunner(g.replies) != runnerID {
			continue
		}
		if found == nil || !g.head.StartedAt.After(at) {
			found = g
		}
	}
	return found
}

func (c *chatledgerConversion) runningAt(seq int64) *chatledgerGroup {
	if c.bySeq == nil {
		c.indexBySeq()
	}
	i, _ := slices.BinarySearchFunc(c.bySeq, seq+1, func(
		e chatledgerSeqGroup,
		t int64,
	) int {
		return cmp.Compare(e.seq, t)
	})
	if i == 0 {
		return nil
	}
	return c.bySeq[i-1].g
}

func (c *chatledgerConversion) indexBySeq() {
	for _, g := range c.groups {
		c.bySeq = append(c.bySeq, seqGroupsOf(g)...)
	}
	slices.SortStableFunc(c.bySeq, func(
		a chatledgerSeqGroup,
		b chatledgerSeqGroup,
	) int {
		return cmp.Compare(a.seq, b.seq)
	})
}

func seqGroupsOf(g *chatledgerGroup) (entries []chatledgerSeqGroup) {
	entries = append(entries, chatledgerSeqGroup{g.head.Seq, g})
	for _, r := range g.replies {
		entries = append(entries, chatledgerSeqGroup{r.Seq, g})
	}
	if g.notice != nil {
		entries = append(entries, chatledgerSeqGroup{g.notice.Seq, g})
	}
	return entries
}

func (c *chatledgerConversion) subagents(agents []ChatledgerLegacySubagent) {
	c.agents = map[string]*chatledgerGroup{}
	for _, a := range agents {
		g := c.turnOf(a.TurnID, a.StartedAt)
		if g == nil || a.ID == "" {
			c.skipf("subagent %s: no turn of the chat holds it", a.ID)
			continue
		}
		c.agents[a.ID] = g
		start := latest(a.StartedAt, g.start)
		c.emit(ruleSubagent, start, a.Seq, ledger.KindSubagent, g.id, a.ID,
			ledger.SubagentBody{Phase: ledger.SubagentStart, Type: a.AgentType})
		stop := ledger.SubagentBody{Phase: ledger.SubagentStop, Result: c.lastMessage(a)}
		if a.EndedAt == nil {
			stop.Status = string(ledger.SubagentInterrupted)
			c.emit(ruleSubagent, latest(g.end, start), a.Seq, ledger.KindSubagent, g.id, a.ID, stop)
			continue
		}
		c.emit(ruleSubagent, latest(*a.EndedAt, start), a.Seq, ledger.KindSubagent, g.id, a.ID, stop)
	}
}

func (c *chatledgerConversion) lastMessage(a ChatledgerLegacySubagent) string {
	if a.Messages == "" || a.Messages == "null" {
		return ""
	}
	var messages []struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(a.Messages), &messages); err != nil {
		c.skipf("subagent %s: messages unreadable: %v", a.ID, err)
		return ""
	}
	if len(messages) == 0 {
		return ""
	}
	return messages[len(messages)-1].Text
}

func (c *chatledgerConversion) tools(tools []ChatledgerLegacyTool) {
	for _, t := range tools {
		g := c.turnOf(t.TurnID, t.StartedAt)
		if g == nil {
			g = c.agents[t.SubagentID]
		}
		if g == nil || t.ID == "" {
			c.skipf("tool %s: no turn of the chat holds it", t.ID)
			continue
		}
		pre := ledger.ToolCall{
			ToolID: t.ID, Phase: ledger.ToolPre, Name: t.Name, Kind: t.Kind, Target: t.Target,
			Locations: c.locations(t), InputRef: t.RequestRef,
		}
		start := latest(t.StartedAt, g.start)
		c.emit(ruleTool, start, t.Seq, ledger.KindToolCall, g.id, t.SubagentID, pre)
		if t.EndedAt == nil {
			continue
		}
		end := ledger.ToolCall{
			ToolID: t.ID, Phase: ledger.ToolFail, Name: t.Name, Kind: t.Kind, ResultRef: t.ResultRef,
			Status: t.Status, Error: t.Error, DurationMS: t.DurationMS, Diff: t.Diff,
		}
		if succeeded(t.Status) {
			end.Phase = ledger.ToolPost
		}
		c.emit(ruleTool, latest(*t.EndedAt, start), t.Seq, ledger.KindToolCall, g.id, t.SubagentID, end)
	}
}

func succeeded(status string) bool {
	return slices.Contains([]string{toolOK, "", toolRunning}, status)
}

func (c *chatledgerConversion) locations(t ChatledgerLegacyTool) (out []ledger.ToolLocation) {
	if t.Locations == "" || t.Locations == "null" {
		return nil
	}
	if err := json.Unmarshal([]byte(t.Locations), &out); err != nil {
		c.skipf("tool %s: locations unreadable: %v", t.ID, err)
		return nil
	}
	return out
}
