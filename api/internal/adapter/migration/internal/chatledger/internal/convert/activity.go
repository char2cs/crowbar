package convert

import (
	"cmp"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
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
) *group.Group {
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

func (c *chatledgerConversion) pendingTurnOf(seq string) *group.Group {
	n, err := strconv.ParseInt(seq, 10, 64)
	if err != nil {
		return nil
	}
	return c.runningAt(n)
}

func (c *chatledgerConversion) openTurnOf(
	runnerID string,
	at time.Time,
) (found *group.Group) {
	for _, g := range c.groups {
		if g.RunnerID != runnerID && firstRunner(g.Replies) != runnerID {
			continue
		}
		if found == nil || !g.Head.StartedAt.After(at) {
			found = g
		}
	}
	return found
}

func (c *chatledgerConversion) runningAt(seq int64) *group.Group {
	if c.bySeq == nil {
		c.indexBySeq()
	}
	i, _ := slices.BinarySearchFunc(c.bySeq, seq+1, func(
		e group.SeqGroup,
		t int64,
	) int {
		return cmp.Compare(e.Seq, t)
	})
	if i == 0 {
		return nil
	}
	return c.bySeq[i-1].G
}

func (c *chatledgerConversion) indexBySeq() {
	for _, g := range c.groups {
		c.bySeq = append(c.bySeq, seqGroupsOf(g)...)
	}
	slices.SortStableFunc(c.bySeq, func(
		a group.SeqGroup,
		b group.SeqGroup,
	) int {
		return cmp.Compare(a.Seq, b.Seq)
	})
}

func seqGroupsOf(g *group.Group) (entries []group.SeqGroup) {
	entries = append(entries, group.SeqGroup{Seq: g.Head.Seq, G: g})
	for _, r := range g.Replies {
		entries = append(entries, group.SeqGroup{Seq: r.Seq, G: g})
	}
	if g.Notice != nil {
		entries = append(entries, group.SeqGroup{Seq: g.Notice.Seq, G: g})
	}
	return entries
}

func (c *chatledgerConversion) subagents(agents []turn.Subagent) {
	c.agents = map[string]*group.Group{}
	for _, a := range agents {
		g := c.turnOf(a.TurnID, a.StartedAt)
		if g == nil || a.ID == "" {
			c.skipf("subagent %s: no turn of the chat holds it", a.ID)
			continue
		}
		c.agents[a.ID] = g
		start := legacychat.Latest(a.StartedAt, g.Start)
		c.emit(ruleSubagent, start, a.Seq, ledgerrow.KindSubagent, g.Id, a.ID,
			subagent.Body{Phase: subagent.Start, Type: a.AgentType})
		stop := subagent.Body{Phase: subagent.Stop, Result: c.lastMessage(a)}
		if a.EndedAt == nil {
			stop.Status = string(subagent.Interrupted)
			c.emit(ruleSubagent, legacychat.Latest(g.End, start), a.Seq, ledgerrow.KindSubagent, g.Id, a.ID, stop)
			continue
		}
		c.emit(ruleSubagent, legacychat.Latest(*a.EndedAt, start), a.Seq, ledgerrow.KindSubagent, g.Id, a.ID, stop)
	}
}

func (c *chatledgerConversion) lastMessage(a turn.Subagent) string {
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

func (c *chatledgerConversion) tools(tools []turn.Tool) {
	for _, t := range tools {
		g := c.turnOf(t.TurnID, t.StartedAt)
		if g == nil {
			g = c.agents[t.SubagentID]
		}
		if g == nil || t.ID == "" {
			c.skipf("tool %s: no turn of the chat holds it", t.ID)
			continue
		}
		pre := tool.Call{
			ToolID: t.ID, Phase: tool.Pre, Name: t.Name, Kind: t.Kind, Target: t.Target,
			Locations: c.locations(t), InputRef: t.RequestRef,
		}
		start := legacychat.Latest(t.StartedAt, g.Start)
		c.emit(ruleTool, start, t.Seq, ledgerrow.KindToolCall, g.Id, t.SubagentID, pre)
		if t.EndedAt == nil {
			continue
		}
		end := tool.Call{
			ToolID: t.ID, Phase: tool.Fail, Name: t.Name, Kind: t.Kind, ResultRef: t.ResultRef,
			Status: t.Status, Error: t.Error, DurationMS: t.DurationMS, Diff: t.Diff,
		}
		if succeeded(t.Status) {
			end.Phase = tool.Post
		}
		c.emit(ruleTool, legacychat.Latest(*t.EndedAt, start), t.Seq, ledgerrow.KindToolCall, g.Id, t.SubagentID, end)
	}
}

func succeeded(status string) bool {
	return slices.Contains([]string{toolOK, "", toolRunning}, status)
}

func (c *chatledgerConversion) locations(t turn.Tool) (out []tool.Location) {
	if t.Locations == "" || t.Locations == "null" {
		return nil
	}
	if err := json.Unmarshal([]byte(t.Locations), &out); err != nil {
		c.skipf("tool %s: locations unreadable: %v", t.ID, err)
		return nil
	}
	return out
}
