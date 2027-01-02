package ledger

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/choice"
	ledgerask "github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func (s State) PendingPrompts() []prompt.Prompt { return s.prompts.Pending() }

func (s State) JoinedPrompts() []prompt.Prompt { return s.prompts.Joined() }

func (s State) Mentions(threadID string) bool { return s.prompts.Mentions(threadID) }

func (s State) Receipt(requestID string) (
	prompt.Prompt,
	bool,
) {
	return s.prompts.Receipt(requestID)
}

func (s State) RunningTurn() (
	turn.Turn,
	bool,
) {
	return s.turns.Running()
}

func (s State) LastTurn() (
	turn.Turn,
	bool,
) {
	return s.turns.Last()
}

func (s State) ReportedEffort() string { return s.turns.Effort() }

func (s State) MovedTurn(r ledgerrow.Row) bool { return s.turns.Moved(r) }

func (s State) ProviderTurn(providerTurnID string) (
	string,
	bool,
) {
	return s.turns.Provider(providerTurnID)
}

func (s State) RunnerTurn(runnerID string) (
	string,
	bool,
) {
	return s.turns.Runner(runnerID)
}

func (s State) LiveRunner() (
	runner.Started,
	bool,
) {
	return s.runners.Live()
}

func (s State) LastExit() (
	runner.Exit,
	bool,
) {
	return s.runners.LastExit()
}

func (s State) LastLaunch(provider string) runner.Started { return s.runners.LastLaunch(provider) }

func (s State) Conversation(provider string) (
	conversation.Conversation,
	bool,
) {
	return s.conversations.Of(provider)
}

func (s State) ClearedAt() time.Time { return s.conversations.ClearedAt() }

func (s State) Conversations() []conversation.Conversation { return s.conversations.All() }

func (s State) PendingAsks() []ledgerask.Pending { return s.asks.Pending() }

func (s State) OpenAsks() []choice.Request { return s.asks.Choices(s.ChatID) }

func (s State) SameAsk(
	scope string,
	a ledgerask.Ask,
) (
	string,
	bool,
) {
	return s.asks.Same(scope, a)
}

func (s State) AsksOfTool(
	scope,
	toolID string,
) []string {
	return s.asks.OfTool(scope, toolID)
}

func (s State) CompactionIn(turnID string) bool { return s.compaction.In(turnID) }

func (s State) Compaction() (
	open bool,
	providerTurnID string,
) {
	return s.compaction.Open()
}

func (s State) PendingMove() (
	move.Move,
	bool,
) {
	return s.moves.Pending()
}

func (s State) FailedMove() (
	move.Move,
	bool,
) {
	return s.moves.Failed()
}

func (s State) LatestMove() (
	move.Move,
	bool,
) {
	return s.moves.Latest()
}

func (s State) MoveReady() (
	move.Move,
	bool,
) {
	m, ok := s.moves.Pending()
	idle := !s.Busy() && !s.prompts.Waiting()
	if !ok || !idle {
		return move.Move{}, false
	}
	return m, true
}

func (s State) Outcome(requestID string) prompt.Outcome {
	if _, waits := s.queue.Of(requestID); waits {
		return prompt.Outcome{State: prompt.FateWaiting}
	}
	if taken, withdrawn := s.queue.Withdrawn(requestID); withdrawn {
		return prompt.Outcome{State: prompt.FateRetracted, TakeBack: taken.TakeBack}
	}
	receipt, sent := s.Receipt(requestID)
	if !sent {
		return prompt.Outcome{State: prompt.FateUnknown}
	}
	outcome := receipt.Outcome()
	current, running := s.RunningTurn()
	isRunning := running && current.RequestID == requestID
	if outcome.State == prompt.FateDelivered && !isRunning {
		return prompt.Outcome{State: prompt.FateConsumed}
	}
	return outcome
}

func (s State) Queue() queue.Book { return s.queue }

func (s State) QueueReady() (
	queue.Message,
	bool,
) {
	waiting := s.queue.Waiting()
	_, held := s.queue.Held()
	_, moving := s.moves.Pending()
	stopped := held || moving || len(s.PendingAsks()) > 0
	compacting, _ := s.Compaction()
	working := s.Busy() || s.prompts.Waiting() || compacting
	quiet := !stopped && !working
	if len(waiting) == 0 || !quiet {
		return queue.Message{}, false
	}
	return waiting[0], true
}

func (s State) LeftDirs() []string { return s.moves.Left() }

func (s State) MovedTo() string { return s.moves.MovedTo() }

func (s State) MoveNote() string { return s.moves.Note() }

func (s State) Plan() []plan.Item { return s.plan.Items() }

func (s State) ShellOf(id string) (
	shell.Shell,
	bool,
) {
	return s.shells.Of(id)
}

func (s State) LiveShells() []string { return s.shells.Live() }

func (s State) Subagents() []subagent.Agent { return s.agents.Live() }

func (s State) SubagentRunning() bool { return s.agents.Running() }

func (s State) SubagentOf(scope string) (
	subagent.Agent,
	bool,
) {
	return s.agents.Of(scope)
}

func (s State) SpawnedBy(toolID string) (
	subagent.Agent,
	bool,
) {
	return s.agents.Spawned(toolID)
}

func (s State) ScopeTurn(scope string) (
	string,
	bool,
) {
	return s.agents.TurnOf(scope)
}

func (s State) ScopeOpen(scope string) bool { return s.agents.Open(scope) }

func (s State) ScopeWaits(scope string) bool { return s.agents.Waits(scope) }

func (s State) ToolTurn(
	scope,
	toolID string,
) (
	string,
	bool,
) {
	return s.tools.Turn(scope, toolID)
}

func (s State) HasToolPhase(
	scope,
	toolID,
	phase string,
) bool {
	return s.tools.HasPhase(scope, toolID, phase)
}

func (s State) ToolAim(
	scope,
	toolID string,
) (
	kind,
	target string,
) {
	return s.tools.Aim(scope, toolID)
}

func (s State) ToolRun(
	scope,
	toolID string,
) (
	cwd,
	handle string,
) {
	return s.tools.Run(scope, toolID)
}

func (s State) OpenToolOfRef(
	scope,
	processRef string,
) (
	string,
	bool,
) {
	return s.tools.OpenOfRef(scope, processRef)
}

func (s State) ToolOpen(
	scope,
	toolID string,
) bool {
	return s.tools.IsOpen(scope, toolID)
}

func (s State) HasToolInput(
	scope,
	toolID string,
) bool {
	return s.tools.HasInput(scope, toolID)
}

func (s State) OpenTool(
	scope,
	name,
	inputKey string,
) (
	id string,
	bound,
	anyOpen bool,
) {
	return s.tools.Open(scope, name, inputKey)
}

func (s State) MessageTurn(
	scope,
	messageID string,
) (
	string,
	bool,
) {
	return s.messages.Turn(scope, messageID)
}

func (s State) HasChunk(
	scope,
	messageID string,
	index int,
) bool {
	return s.messages.HasChunk(scope, messageID, index)
}

func (s State) LastMessage(turnID string) (
	string,
	bool,
) {
	return s.messages.Last(turnID)
}

func (s State) WholeText(
	scope,
	messageID string,
) string {
	return s.messages.Whole(scope, messageID)
}

func (s State) Reply(turnID string) (
	messageID,
	text string,
	ok bool,
) {
	id := ledgermessage.ReplyID(turnID)
	if !s.HasChunk("", id, ledgermessage.IndexComplete) {
		return "", "", false
	}
	return id, s.WholeText("", id), true
}

func (s State) ReplyBefore(turnID string) (
	prev,
	reply string,
	ok bool,
) {
	if _, spoke := s.messages.Last(turnID); spoke {
		return "", "", false
	}
	prev, ok = s.turns.Before(turnID)
	if !ok {
		return "", "", false
	}
	id := ledgermessage.ReplyID(prev)
	if last, _ := s.messages.Last(prev); last != id || !s.HasChunk("", id, ledgermessage.IndexComplete) {
		return "", "", false
	}
	return prev, s.WholeText("", id), true
}
