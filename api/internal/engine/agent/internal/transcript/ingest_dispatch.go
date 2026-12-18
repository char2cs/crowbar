package transcript

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var errChatGone = fmt.Errorf("transcript: hook: the runner's chat is gone: %w", problem.ErrNotFound)

func (r *Ingest) Dispatch(
	ctx context.Context,
	runner session.Runner,
	agent port.HookAgent,
	ev canonical.Event,
	raw []byte,
	channel session.Channel,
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
	if denial, ok := guardLeftFolder(st, agent, ev, raw, channel); ok {
		return denial, "", nil
	}
	src := RowSource{
		RunnerID: runner.ID, Provider: runner.ProviderID, SessionID: boundSession(st, runner.ProviderID),
		Persists: agent.Turns.SessionPersists(), Channel: channel,
	}
	frame := heldFrame{runner: runner, agent: agent, ev: ev, raw: raw, channel: channel}
	if parked, err := r.placeScope(ctx, chatID, st, frame, &src); parked || err != nil {
		return nil, "", err
	}
	if handled, err := r.settleSession(ctx, runner, ev, st, src); handled || err != nil {
		return nil, "", err
	}
	return r.record(ctx, chatID, frame, src)
}

func (r *Ingest) settleSession(
	ctx context.Context,
	runner session.Runner,
	ev canonical.Event,
	st ledger.State,
	src RowSource,
) (
	handled bool,
	err error,
) {
	topLevelStart := src.Scope == "" && ev.Kind == hook.SessionStart
	switch {
	case topLevelStart && !startsOn(st, runner.ID):
		return true, fmt.Errorf("transcript: hook: a past runner's session: %w", port.ErrHookNotRecorded)
	case topLevelStart:
		return true, r.deps.Turns.HandleSessionStart(ctx, runner, ev)
	case acknowledgedOnly(ev, src):
		return true, nil
	case !Records(ev.Kind):
		return true, fmt.Errorf("transcript: hook: %s: %w", ev.Kind, port.ErrHookNotRecorded)
	}
	return false, nil
}

func (r *Ingest) record(
	ctx context.Context,
	chatID string,
	frame heldFrame,
	src RowSource,
) (
	reply []byte,
	ask string,
	err error,
) {
	capability := r.prepare(ctx, chatID, frame, &src)
	release := r.deps.Naming.Naming()
	fx, err := r.commit(ctx, chatID, frame.runner.ID, frame.ev, src, r.deps.Payloads.Put(ctx, frame.ev.Tool))
	release()
	if err != nil {
		return nil, "", fmt.Errorf("transcript: hook: %s: %w", frame.ev.Kind, err)
	}
	if fx.HoldAsk != "" {
		r.deps.Answers.Hold(port.AnswerPrompt{
			ChoiceID: fx.HoldAsk, ChatID: chatID, RunnerID: frame.runner.ID, Event: frame.ev.Kind,
			Raw: slices.Clone(frame.raw), Keys: capability,
		})
	}
	return fx.Reply, fx.HoldAsk, nil
}

func acknowledgedOnly(
	ev canonical.Event,
	src RowSource,
) bool {
	return ev.Kind == hook.SessionEnd || src.Scope != "" && ev.Kind == hook.SessionStart
}

func (r *Ingest) withRunnerDir(
	ctx context.Context,
	runner session.Runner,
	ev canonical.Event,
) canonical.Event {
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

func (r *Ingest) chatState(
	ctx context.Context,
	runner session.Runner,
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

func (r *Ingest) surfaceGated(
	runnerID string,
	agent port.HookAgent,
	kind string,
) bool {
	surfaces := agent.Routing.EventSurfaces(kind)
	if len(surfaces) == 0 {
		return false
	}
	surface := session.SurfaceChat
	if r.deps.Surface.ShowingNativeView(runnerID) {
		surface = session.SurfaceTerminal
	}
	return !slices.Contains(surfaces, surface)
}

func (r *Ingest) chatForRunner(
	ctx context.Context,
	runner session.Runner,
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

func (r *Ingest) Mark(
	ctx context.Context,
	runner session.Runner,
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
