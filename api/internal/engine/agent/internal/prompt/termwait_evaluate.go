package prompt

import (
	"context"

	modelanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelsession "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (w *Termwait) evaluate(
	ctx context.Context,
	runner modelsession.Runner,
	prev termwaitScreenCache,
) (
	verdict transcript.AliasAgentTerminalWait,
	screen termwaitScreenCache,
	ends bool,
) {
	state, err := w.deps.Ledger.State(ctx, runner.CurrentChatID)
	if err != nil {
		return transcript.AliasAgentTerminalWait{}, prev, false
	}
	if runner.TerminalSession == "" {
		return transcript.AliasAgentTerminalWait{}, termwaitScreenCache{}, false
	}
	busy := state.Busy()
	working := busy || len(state.PendingPrompts()) > 0
	asking := len(state.OpenAsks()) > 0
	askedWhileBusy := busy && asking
	if !busy && asking {
		return transcript.AliasAgentTerminalWait{}, prev, false
	}
	screen = w.readScreen(ctx, runner, prev)
	changedNotice := screen.notice != prev.notice || screen.session != prev.session
	endsTurn := screen.notice.EndsTurn && changedNotice
	ends = working && endsTurn
	if ends && askedWhileBusy {
		return transcript.AliasAgentTerminalWait{}, prev, false
	}
	if askedWhileBusy && screen.matched.Waiting {
		return transcript.AliasAgentTerminalWait{}, screen, ends
	}
	return screen.matched, screen, ends
}

func (w *Termwait) readScreen(
	ctx context.Context,
	runner modelsession.Runner,
	prev termwaitScreenCache,
) (
	screen termwaitScreenCache,
) {
	fresh := prev.session != runner.TerminalSession
	since := prev.gen
	if fresh {
		since = 0
	}
	text, gen, changed := w.deps.Screens.Screen(runner.TerminalSession, since)
	unseen := gen == 0 || fresh
	if !changed && unseen {
		return termwaitScreenCache{session: runner.TerminalSession}
	}
	repeated := !fresh && prev.text == text
	if !changed || repeated {
		screen = prev
		screen.gen = gen
		return screen
	}
	screen = termwaitScreenCache{session: runner.TerminalSession, gen: gen, text: text}
	w.match(ctx, runner, &screen)
	return screen
}

func (w *Termwait) match(
	ctx context.Context,
	runner modelsession.Runner,
	screen *termwaitScreenCache,
) {
	screens, ok := w.deps.Providers.Screens(ctx, runner.ProviderID)
	if !ok {
		return
	}
	if prompt, matched := screens.MatchTerminalPrompt(screen.text); matched {
		screen.matched = transcript.AliasAgentTerminalWait{Waiting: true, Kind: prompt.Kind, Answers: waitAnswers(prompt)}
	}
	if notice, matched := screens.MatchTerminalNotice(screen.text); matched {
		screen.notice = notice
	}
}

func waitAnswers(
	prompt terminal.Prompt,
) (
	out []modelanswer.Terminal,
) {
	for _, answer := range prompt.Answers {
		out = append(out, modelanswer.Terminal{ID: answer.ID, Label: answer.Label, Keys: answer.Keys})
	}
	return out
}
