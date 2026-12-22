package transcript

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/holdback"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
)

var errChatGone = fmt.Errorf("transcript: hook: the runner's chat is gone: %w", problem.ErrNotFound)

func (r *ingester) Dispatch(
	ctx context.Context,
	runner model.Runner,
	agent port.HookAgent,
	ev canonical.Event,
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
	if denial, ok := admission.LeftFolder(st, agent, ev, raw, channel); ok {
		return denial, "", nil
	}
	src := ingest.Source{
		RunnerID: runner.ID, Provider: runner.ProviderID, SessionID: admission.BoundSession(st, runner.ProviderID),
		Persists: agent.Turns.SessionPersists(), Channel: channel,
	}
	frame := holdback.Frame{Runner: runner, Agent: agent, Ev: ev, Raw: raw, Channel: channel}
	if parked, err := r.placeScope(ctx, chatID, st, frame, &src); parked || err != nil {
		return nil, "", err
	}
	if handled, err := r.settleSession(ctx, runner, ev, st, src); handled || err != nil {
		return nil, "", err
	}
	return r.record(ctx, chatID, frame, src)
}

func (r *ingester) settleSession(
	ctx context.Context,
	runner model.Runner,
	ev canonical.Event,
	st ledger.State,
	src ingest.Source,
) (
	handled bool,
	err error,
) {
	topLevelStart := src.Scope == "" && ev.Kind == canonical.HookSessionStart
	switch {
	case topLevelStart && !ingest.StartsOn(st, runner.ID):
		return true, fmt.Errorf("transcript: hook: a past runner's session: %w", hook.ErrNotRecorded)
	case topLevelStart:
		return true, r.deps.Turns.HandleSessionStart(ctx, runner, ev)
	case acknowledgedOnly(ev, src):
		return true, nil
	case !mapper.Records(ev.Kind):
		return true, fmt.Errorf("transcript: hook: %s: %w", ev.Kind, hook.ErrNotRecorded)
	}
	return false, nil
}

func (r *ingester) record(
	ctx context.Context,
	chatID string,
	frame holdback.Frame,
	src ingest.Source,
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
		r.deps.Answers.Hold(answer.Prompt{
			ChoiceID: fx.HoldAsk, ChatID: chatID, RunnerID: frame.Runner.ID, Event: frame.Ev.Kind,
			Raw: slices.Clone(frame.Raw), Keys: capability,
		})
	}
	return fx.Reply, fx.HoldAsk, nil
}

func acknowledgedOnly(
	ev canonical.Event,
	src ingest.Source,
) bool {
	return ev.Kind == canonical.HookSessionEnd || src.Scope != "" && ev.Kind == canonical.HookSessionStart
}

func (r *ingester) withRunnerDir(
	ctx context.Context,
	runner model.Runner,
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

func (r *ingester) chatState(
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

func (r *ingester) surfaceGated(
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

func (r *ingester) chatForRunner(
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

func (r *ingester) Mark(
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

func (r *ingester) FailTurnOnNotice(
	ctx context.Context,
	runner model.Runner,
	notice provider.TerminalNotice,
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
	return slices.ContainsFunc(st.PendingPrompts(), func(prompt modelprompt.Prompt) bool {
		return prompt.RunnerID == runnerID
	})
}
