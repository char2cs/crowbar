package ingest

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/guard"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/held"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var errChatGone = fmt.Errorf("transcript: hook: the runner's chat is gone: %w", problem.ErrNotFound)

func (r *ingest) Dispatch(
	ctx context.Context,
	runner model.Runner,
	agent port.HookAgent,
	ev model.CanonicalEvent,
	raw []byte,
	channel model.Channel,
) (
	reply []byte,
	ask string,
	err error,
) {
	if r.surfaceGated(runner.ID, agent, ev.Kind) {
		return nil, "", nil
	}
	chatID, st, err := r.chatState(ctx, runner)
	if err != nil {
		return nil, "", err
	}
	ev = r.withRunnerDir(ctx, runner, ev)
	if denial, ok := guard.LeftFolder(st, agent, ev, raw, channel); ok {
		return denial, "", nil
	}
	src := row.Source{
		RunnerID: runner.ID, Provider: runner.ProviderID, SessionID: conversation.BoundSession(st, runner.ProviderID),
		Persists: agent.Turns.SessionPersists(), Channel: channel,
	}
	frame := held.Frame{Runner: runner, Agent: agent, Ev: ev, Raw: raw, Channel: channel}
	if parked, err := r.placeScope(ctx, chatID, st, frame, &src); parked || err != nil {
		return nil, "", err
	}
	if handled, err := r.settleSession(ctx, runner, ev, st, src); handled || err != nil {
		return nil, "", err
	}
	return r.record(ctx, chatID, frame, src)
}

func (r *ingest) settleSession(
	ctx context.Context,
	runner model.Runner,
	ev model.CanonicalEvent,
	st ledger.State,
	src row.Source,
) (
	handled bool,
	err error,
) {
	topLevelStart := src.Scope == "" && ev.Kind == model.HookSessionStart
	switch {
	case topLevelStart && !turn.StartsOn(st, runner.ID):
		return true, fmt.Errorf("transcript: hook: a past runner's session: %w", port.ErrHookNotRecorded)
	case topLevelStart:
		return true, r.deps.Turns.HandleSessionStart(ctx, runner, ev)
	case acknowledgedOnly(ev, src):
		return true, nil
	case !transcript.Records(ev.Kind):
		return true, fmt.Errorf("transcript: hook: %s: %w", ev.Kind, port.ErrHookNotRecorded)
	}
	return false, nil
}

func (r *ingest) record(
	ctx context.Context,
	chatID string,
	frame held.Frame,
	src row.Source,
) (
	reply []byte,
	ask string,
	err error,
) {
	capability := r.prepare(ctx, chatID, frame, &src)
	release := r.deps.Naming.Naming()
	fx, err := r.Commit(ctx, chatID, frame.Runner.ID, frame.Ev, src, r.deps.Payloads.Put(ctx, frame.Ev.Tool))
	release()
	if err != nil {
		return nil, "", fmt.Errorf("transcript: hook: %s: %w", frame.Ev.Kind, err)
	}
	if fx.HoldAsk != "" {
		r.deps.Answers.Hold(port.AnswerPrompt{
			ChoiceID: fx.HoldAsk, ChatID: chatID, RunnerID: frame.Runner.ID, Event: frame.Ev.Kind,
			Raw: slices.Clone(frame.Raw), Keys: capability,
		})
	}
	return fx.Reply, fx.HoldAsk, nil
}

func acknowledgedOnly(
	ev model.CanonicalEvent,
	src row.Source,
) bool {
	return ev.Kind == model.HookSessionEnd || src.Scope != "" && ev.Kind == model.HookSessionStart
}

func (r *ingest) withRunnerDir(
	ctx context.Context,
	runner model.Runner,
	ev model.CanonicalEvent,
) model.CanonicalEvent {
	if ev.Tool == nil || ev.Tool.Cwd != "" {
		return ev
	}
	cwd, err := r.deps.Dirs.Cwd(ctx, runner.CurrentChatID)
	if err != nil || cwd == "" {
		return ev
	}
	tool := *ev.Tool
	tool.Cwd = cwd
	ev.Tool = &tool
	return ev
}

func (r *ingest) chatState(
	ctx context.Context,
	runner model.Runner,
) (
	chatID string,
	st ledger.State,
	err error,
) {
	chatID, err = r.chatForRunner(ctx, runner)
	if err != nil {
		return "", ledger.State{}, err
	}
	st, err = r.deps.Ledger.State(ctx, chatID)
	if err != nil {
		return "", ledger.State{}, fmt.Errorf("transcript: ingest hook: read the chat's bound session: %w", err)
	}
	return chatID, st, nil
}

func (r *ingest) surfaceGated(
	runnerID string,
	agent port.HookAgent,
	kind string,
) bool {
	surfaces := agent.Routing.EventSurfaces(kind)
	if len(surfaces) == 0 {
		return false
	}
	surface := model.SurfaceChat
	if r.deps.Surface.ShowingNativeView(runnerID) {
		surface = model.SurfaceTerminal
	}
	return !slices.Contains(surfaces, surface)
}

func (r *ingest) chatForRunner(
	ctx context.Context,
	runner model.Runner,
) (
	string,
	error,
) {
	if runner.CurrentChatID == "" {
		return "", errChatGone
	}
	present, err := r.deps.Threads.Present(ctx, runner.CurrentChatID)
	if err != nil {
		return "", fmt.Errorf("transcript: hook: chat: %w", err)
	}
	if !present {
		return "", errChatGone
	}
	return runner.CurrentChatID, nil
}

func (r *ingest) Mark(
	ctx context.Context,
	runner model.Runner,
	row ledger.Row,
) error {
	chatID, err := r.chatForRunner(ctx, runner)
	if err != nil {
		return err
	}
	if _, _, err := r.deps.Ledger.Append(ctx, chatID, row); err != nil {
		return fmt.Errorf("transcript: hook: mark: %w", err)
	}
	return nil
}

func (r *ingest) MatchTerminalNotice(
	ctx context.Context,
	providerID string,
	screen string,
) (
	model.TerminalNotice,
	bool,
) {
	screens, ok := r.deps.Screens.Screens(ctx, providerID)
	if !ok {
		return model.TerminalNotice{}, false
	}
	return screens.MatchTerminalNotice(screen)
}

func (r *ingest) MatchTerminalPrompt(
	ctx context.Context,
	providerID string,
	screen string,
) (
	model.TerminalPrompt,
	bool,
) {
	screens, ok := r.deps.Screens.Screens(ctx, providerID)
	if !ok {
		return model.TerminalPrompt{}, false
	}
	return screens.MatchTerminalPrompt(screen)
}

func (r *ingest) FailTurnOnNotice(
	ctx context.Context,
	runner model.Runner,
	notice model.TerminalNotice,
) {
	chatID, err := r.chatForRunner(ctx, runner)
	if err != nil {
		return
	}
	live := r.unrecorded(chatID, runner.ID)
	rows, _, err := r.deps.Ledger.Do(ctx, chatID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		if !noticeEnds(st, runner.ID) {
			return nil, nil
		}
		return stop.NoticeRows(st, runner.ID, notice, live)
	})
	if err != nil {
		slog.WarnContext(ctx, "transcript: fail turn on terminal notice", "chat_id", chatID, "err", err)
		return
	}
	if len(rows) == 0 {
		return
	}
	r.retiring.Forget(chatID, runner.ID, "")
	slog.InfoContext(ctx, "transcript: a terminal notice ended the turn",
		"chat_id", chatID, "runner_id", runner.ID, "notice", notice.Kind)
}

func noticeEnds(
	st ledger.State,
	runnerID string,
) bool {
	if turn, running := st.RunningTurn(); running {
		return turn.RunnerID == runnerID
	}
	return slices.ContainsFunc(st.PendingPrompts(), func(prompt ledger.Prompt) bool {
		return prompt.RunnerID == runnerID
	})
}
