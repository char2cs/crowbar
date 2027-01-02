package ledger

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/internal/invocation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message/fold"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/plan"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/queue"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/shell"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
)

type State struct {
	ChatID string
	head   int64

	prompts       prompt.Book
	queue         queue.Book
	conversations conversation.Book
	runners       runner.Book
	turns         lifecycle.Fold
	agents        subagent.Book
	plan          plan.Book
	moves         move.Book
	shells        shell.Book
	asks          ask.Book
	messages      fold.Index
	tools         invocation.Index
	compaction    marker.Compaction
}

func Fold(
	chatID string,
	rows []ledgerrow.Row,
) (s State) {
	s = State{ChatID: chatID}
	for _, r := range rows {
		s.Apply(r)
	}
	return s
}

func (s State) Clone() State {
	s.prompts = s.prompts.Clone()
	s.queue = s.queue.Clone()
	s.conversations = s.conversations.Clone()
	s.runners = s.runners.Clone()
	s.turns = s.turns.Clone()
	s.agents = s.agents.Clone()
	s.plan = s.plan.Clone()
	s.moves = s.moves.Clone()
	s.shells = s.shells.Clone()
	s.asks = s.asks.Clone()
	s.messages = s.messages.Clone()
	s.tools = s.tools.Clone()
	return s
}

func (s State) Head() int64 { return s.head }

func (s State) Busy() bool {
	_, ok := s.turns.Running()
	return ok || len(s.Subagents()) > 0
}

func (s State) HasOpenWork() bool {
	_, running := s.turns.Running()
	_, live := s.runners.Live()
	_, moving := s.moves.Pending()
	queued := len(s.queue.Waiting()) > 0
	return s.prompts.Waiting() || running || live || len(s.Subagents()) > 0 || moving || queued
}
