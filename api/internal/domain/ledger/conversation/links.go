package conversation

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
)

type links struct {
	tells []Key
	needs []Key
	opens bool
}

func linksOf(
	r row.Row,
) (
	found links,
) {
	var id identity
	if err := json.Unmarshal(r.Body, &id); err != nil {
		return links{}
	}
	if name, ok := namers()[r.Kind]; ok {
		found = name(r, id)
	}
	if r.TurnID != "" && r.Kind != row.KindUserMessage {
		found.needs = append(found.needs, TurnKey(r.TurnID))
	}
	if r.Scope != "" {
		found.needs = append(found.needs, SubagentKey(r.Scope))
	}
	return found
}

func namers() map[row.Kind]func(row.Row, identity) links {
	return map[row.Kind]func(row.Row, identity) links{
		row.KindUserMessage:   promptOpened,
		row.KindPromptSettled: promptSettled,
		row.KindTurnStarted:   turnStarted,
		row.KindAssistantText: said,
		row.KindToolCall:      called,
		row.KindAsk:           asked,
		row.KindAskResolved:   resolved,
		row.KindSubagent:      delegated,
		row.KindPlan:          planned,
		row.KindShell:         shelled,
		row.KindMove:          moved,
		row.KindPromptQueued:  promptOpened,
		row.KindQueue:         queueHeld,
	}
}

func promptOpened(
	_ row.Row,
	id identity,
) links {
	if id.RequestID == "" {
		return links{}
	}
	return links{tells: []Key{PromptKey(id.RequestID)}, opens: true}
}

func promptSettled(
	_ row.Row,
	id identity,
) links {
	return continued(PromptKey(id.RequestID))
}

func turnStarted(
	r row.Row,
	id identity,
) (
	started links,
) {
	if r.Scope != "" {
		return links{}
	}
	started = links{tells: []Key{TurnKey(r.TurnID)}, opens: true}
	if id.RequestID != "" {
		started.needs = []Key{PromptKey(id.RequestID)}
	}
	return started
}

func said(
	r row.Row,
	id identity,
) (
	text links,
) {
	text = links{tells: []Key{MessageKey(r.TurnID, id.MessageID)}}
	if id.Reply != "" && id.Reply != id.MessageID {
		text.needs = []Key{MessageKey(r.TurnID, id.Reply)}
	}
	return text
}

func called(
	_ row.Row,
	id identity,
) (
	call links,
) {
	call = opensAt(tool.Pre, id, CallKey(id.ToolID))
	if id.AddressesScope != "" {
		call.needs = append(call.needs, SubagentKey(id.AddressesScope))
	}
	return call
}

func asked(
	_ row.Row,
	id identity,
) (
	ask links,
) {
	ask = links{tells: []Key{AskKey(id.AskID)}, opens: true}
	if id.ToolID != "" {
		ask.needs = []Key{CallKey(id.ToolID)}
	}
	return ask
}

func resolved(
	_ row.Row,
	id identity,
) links {
	return continued(AskKey(id.AskID))
}

func delegated(
	r row.Row,
	id identity,
) (
	agent links,
) {
	if r.Scope != "" {
		agent.tells = append(agent.tells, SubagentKey(r.Scope))
	}
	if id.SpawnToolID != "" {
		agent.tells = append(agent.tells, CallKey(id.SpawnToolID))
		agent.needs = append(agent.needs, CallKey(id.SpawnToolID))
	}
	agent.opens = id.Phase == subagent.Start && r.Scope != ""
	return agent
}

func planned(
	r row.Row,
	id identity,
) links {
	if id.Op == plan.Replace {
		return opened(PlanKey(r.Scope))
	}
	return continued(PlanKey(r.Scope))
}

func shelled(
	_ row.Row,
	id identity,
) links {
	return opensAt(shell.Start, id, ShellKey(id.ShellID))
}

func moved(
	_ row.Row,
	id identity,
) links {
	return opensAt(move.Requested, id, MoveKey(id.RequestID))
}

func queueHeld(
	_ row.Row,
	id identity,
) links {
	if id.Phase != queue.Held {
		return links{}
	}
	return opened(QueueKey())
}

func opened(
	key Key,
) links {
	return links{tells: []Key{key}, opens: true}
}

func continued(
	key Key,
) links {
	return links{tells: []Key{key}, needs: []Key{key}}
}

func opensAt(
	start string,
	id identity,
	key Key,
) links {
	if start == id.Phase {
		return opened(key)
	}
	return continued(key)
}
