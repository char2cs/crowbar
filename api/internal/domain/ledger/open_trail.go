package ledger

import "github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"

func (s State) OpenTrail() *conversation.Trail {
	var keys []conversation.Key
	var turns []string
	open := func(
		turnID string,
		key conversation.Key,
	) {
		keys, turns = append(keys, key), append(turns, turnID)
	}
	if turn, ok := s.RunningTurn(); ok {
		open(turn.ID, conversation.TurnKey(turn.ID))
		if len(s.Plan()) > 0 {
			open(turn.ID, conversation.PlanKey(""))
		}
	}
	for _, ask := range s.PendingAsks() {
		open(ask.TurnID, conversation.AskKey(ask.AskID))
	}
	for _, agent := range s.Subagents() {
		open(agent.TurnID, agentKey(agent.Scope, agent.SpawnToolID))
	}
	for _, prompt := range s.PendingPrompts() {
		open(prompt.TurnID, conversation.PromptKey(prompt.RequestID))
	}
	for _, queued := range s.Queue().Waiting() {
		open("", conversation.PromptKey(queued.RequestID))
	}
	if hold, held := s.Queue().Held(); held {
		open("", conversation.QueueKey())
		open("", conversation.PromptKey(hold.RequestID))
	}
	for _, id := range s.LiveShells() {
		shell, _ := s.ShellOf(id)
		open(shell.TurnID, conversation.ShellKey(id))
	}
	return conversation.NewTrail(keys, turns)
}

func agentKey(
	scope string,
	spawnToolID string,
) conversation.Key {
	if scope == "" {
		return conversation.CallKey(spawnToolID)
	}
	return conversation.SubagentKey(scope)
}
