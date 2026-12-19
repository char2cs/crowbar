package termwait

import (
	"context"

	modelanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait/internal/frame"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func (w *Watcher) Sweep(
	ctx context.Context,
) {
	w.sweep(ctx)
}

func (w *Watcher) sweep(
	ctx context.Context,
) bool {
	runners := w.deps.Runners.Started()
	changes, endings := w.fold(ctx, runners)
	for _, change := range changes {
		w.deps.Publish(change.ThreadID, change.Wait)
	}
	for _, ending := range endings {
		w.deps.OnNotice(ctx, ending.Runner, ending.Notice)
	}
	return len(runners) > 0
}

func (w *Watcher) fold(
	ctx context.Context,
	runners []session.Runner,
) (
	changes []frame.Change,
	endings []frame.Ending,
) {
	prev := w.snapshot()
	next := make(map[string]frame.State, len(runners))
	for _, runner := range runners {
		threadID := runner.CurrentChatID
		if threadID == "" {
			continue
		}
		was := prev[threadID]
		verdict, screen, ends := w.evaluate(ctx, runner, was.Screen)
		next[threadID] = frame.State{Screen: screen, Published: verdict}
		if !verdict.Equal(was.Published) {
			changes = append(changes, frame.Change{ThreadID: threadID, Wait: verdict})
		}
		if ends {
			endings = append(endings, frame.Ending{Runner: runner, Notice: screen.Notice})
		}
	}
	changes = append(changes, departed(prev, next)...)
	w.replace(next)
	return changes, endings
}

func departed(
	prev map[string]frame.State,
	next map[string]frame.State,
) (
	changes []frame.Change,
) {
	for threadID, was := range prev {
		_, still := next[threadID]
		if still || !was.Published.Waiting {
			continue
		}
		changes = append(changes, frame.Change{ThreadID: threadID, Wait: transcript.AliasAgentTerminalWait{}})
	}
	return changes
}

func (w *Watcher) evaluate(
	ctx context.Context,
	runner session.Runner,
	prev frame.Cache,
) (
	verdict transcript.AliasAgentTerminalWait,
	screen frame.Cache,
	ends bool,
) {
	state, err := w.deps.Ledger.State(ctx, runner.CurrentChatID)
	if err != nil {
		return transcript.AliasAgentTerminalWait{}, prev, false
	}
	if runner.TerminalSession == "" {
		return transcript.AliasAgentTerminalWait{}, frame.Cache{}, false
	}
	busy := state.Busy()
	working := busy || len(state.PendingPrompts()) > 0
	asking := len(state.OpenAsks()) > 0
	askedWhileBusy := busy && asking
	if !busy && asking {
		return transcript.AliasAgentTerminalWait{}, prev, false
	}
	screen = w.readScreen(ctx, runner, prev)
	changedNotice := screen.Notice != prev.Notice || screen.Session != prev.Session
	endsTurn := screen.Notice.EndsTurn && changedNotice
	ends = working && endsTurn
	if ends && askedWhileBusy {
		return transcript.AliasAgentTerminalWait{}, prev, false
	}
	if askedWhileBusy && screen.Matched.Waiting {
		return transcript.AliasAgentTerminalWait{}, screen, ends
	}
	return screen.Matched, screen, ends
}

func (w *Watcher) readScreen(
	ctx context.Context,
	runner session.Runner,
	prev frame.Cache,
) (
	screen frame.Cache,
) {
	fresh := prev.Session != runner.TerminalSession
	since := prev.Gen
	if fresh {
		since = 0
	}
	text, gen, changed := w.deps.Screens.Screen(runner.TerminalSession, since)
	unseen := gen == 0 || fresh
	if !changed && unseen {
		return frame.Cache{Session: runner.TerminalSession}
	}
	repeated := !fresh && prev.Text == text
	if !changed || repeated {
		screen = prev
		screen.Gen = gen
		return screen
	}
	screen = frame.Cache{Session: runner.TerminalSession, Gen: gen, Text: text}
	w.match(ctx, runner, &screen)
	return screen
}

func (w *Watcher) match(
	ctx context.Context,
	runner session.Runner,
	screen *frame.Cache,
) {
	screens, ok := w.deps.Providers.Screens(ctx, runner.ProviderID)
	if !ok {
		return
	}
	if prompt, matched := screens.MatchTerminalPrompt(screen.Text); matched {
		screen.Matched = transcript.AliasAgentTerminalWait{Waiting: true, Kind: prompt.Kind, Answers: waitAnswers(prompt)}
	}
	if notice, matched := screens.MatchTerminalNotice(screen.Text); matched {
		screen.Notice = notice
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
