package ingest

import (
	"context"
	"log/slog"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/commit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/conversation"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/held"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func (r *ingest) Commit(
	ctx context.Context,
	chatID string,
	runnerID string,
	ev canonical.Event,
	src row.Source,
	refs payload.Refs,
) (
	row.Effects,
	error,
) {
	var done commit.IngestCommitted
	err := r.attempt(runnerID, ev, src, func(with row.Source) (err error) {
		done, err = r.write(ctx, chatID, ev, with, refs)
		return err
	})
	if err != nil {
		return row.Effects{}, err
	}
	r.settle(ctx, chatID, runnerID, ev, done)
	return done.Fx, nil
}

func (r *ingest) write(
	ctx context.Context,
	chatID string,
	ev canonical.Event,
	src row.Source,
	refs payload.Refs,
) (
	done commit.IngestCommitted,
	err error,
) {
	done.Rows, done.After, err = r.deps.Ledger.Do(ctx, chatID, func(
		st modelledger.State,
	) (
		rows []modelledger.Row,
		err error,
	) {
		rows, done.Fx, err = transcript.Map(st, ev, src, refs)
		done.Fx.Bound = subagent.BoundScope(rows)
		return rows, err
	})
	return done, err
}

func (r *ingest) attempt(
	runnerID string,
	ev canonical.Event,
	src row.Source,
	write func(row.Source) error,
) error {
	if !src.OpensTurn && !endsOwnTurn(ev.Kind) {
		return write(src)
	}
	opened, err := r.deps.Turns.TurnRunner(runnerID, func(model.Runner) error {
		held := src
		held.Held = true
		return write(held)
	})
	if opened {
		return err
	}
	src.Held = false
	return write(src)
}

func endsOwnTurn(
	kind string,
) bool {
	return kind == canonical.HookUserPrompt || kind == canonical.HookTurnStop || kind == canonical.HookSubagentResult
}

func (r *ingest) settle(
	ctx context.Context,
	chatID string,
	runnerID string,
	ev canonical.Event,
	done commit.IngestCommitted,
) {
	fx := done.Fx
	if fx.Live != nil {
		r.publishLive(chatID, runnerID, *fx.Live)
	}
	if len(done.Rows) > 0 {
		r.retiring.DropRecorded(chatID, runnerID, done.After)
	}
	if fx.Title != "" {
		r.rename(ctx, chatID, fx.Title)
	}
	if fx.Ended != "" {
		r.retiring.Forget(chatID, runnerID, fx.Ended)
	}
	if fx.Bound != "" {
		r.drain(ctx, chatID, fx.Bound)
	}
	if !conversation.StartingSubagent(done.After) {
		r.settleUnclaimed(ctx, chatID, r.releasing.Release(chatID))
	}
	if fx.Unbound != "" {
		slog.WarnContext(ctx, "transcript: ingest hook: an ask's input names none of its tool's open calls",
			"chat_id", chatID, "tool_name", ev.Choice.ToolName, "ask_id", fx.Unbound)
	}
}

func (r *ingest) rename(
	ctx context.Context,
	chatID string,
	prompt string,
) {
	err := r.deps.Titles.RenameThread(ctx, chatID, commit.DeriveTitle(prompt), "derived")
	if err != nil {
		slog.WarnContext(ctx, "transcript: ingest hook: derived title", "err", err, "chat_id", chatID)
	}
}

const (
	compactStartEvent = "compact_start"
	promptWire        = "prompt"
)

func (r *ingest) prepare(
	ctx context.Context,
	chatID string,
	frame held.Frame,
	src *row.Source,
) (
	capability answer.Capability,
) {
	agent, ev, runner := frame.Agent, frame.Ev, frame.Runner
	src.Command = agent.Prompts.PromptIsCommand
	src.EndsAtAction = agent.Turns.AnswerEndsAtAction()
	src.OpensTurn = agent.Turns.OpensTurn(ev.Kind)
	if stop.EndsText(ev.Kind) && src.EndsAtAction {
		src.Live.Answers = r.observing.Unrecorded(chatID, runner.ID, "", delta.KindAnswer)
	}
	switch ev.Kind {
	case canonical.HookUserPrompt:
		src.Prompt = r.promptOf(ctx, chatID, runner, agent, ev.Message)
	case canonical.HookPermission, canonical.HookElicitation:
		var ok bool
		capability, ok = agent.Answers.AnswerCapability(ev.Kind)
		src.Answerable = ok && len(frame.Raw) <= port.MaxAnswerPayload && !r.deps.Surface.ShowingNativeView(runner.ID)
	case canonical.HookCompactPre, canonical.HookCompactPost:
		src.CompactCommand = compactCommand(agent)
		src.Manual = ev.Kind == canonical.HookCompactPre && r.manual.Consume(chatID)
	case canonical.HookTurnStop, canonical.HookTurnFailed, canonical.HookIdle:
		src.Live = r.unrecorded(chatID, runner.ID)
	}
	return capability
}

func compactCommand(
	agent port.HookAgent,
) string {
	wire, payload, ok := agent.Routing.OutboundCall(compactStartEvent, nil)
	if !ok || wire != promptWire {
		return ""
	}
	return strings.TrimSpace(payload["text"])
}

func (r *ingest) promptOf(
	ctx context.Context,
	chatID string,
	runner model.Runner,
	agent port.HookAgent,
	text string,
) row.Prompt {
	remainder, injected := r.deps.Prefixes.ConsumeInjectedPrefix(runner.ID, text)
	switch {
	case injected && remainder == "":
		return row.Prompt{}
	case injected:
		text = remainder
	case agent.Prompts.MatchInjectedPrompt(text):
		return row.Prompt{Text: text, Origin: ledger.OriginHarness}
	}
	text = r.restoredRefs(ctx, chatID, runner.ID, text)
	chars, escape := agent.Prompts.PromptLeadingSigils()
	return row.Prompt{Text: r.deps.Sigils.Strip(chars, escape, chatID, text), Origin: ledger.OriginProvider}
}

func (r *ingest) restoredRefs(
	ctx context.Context,
	chatID string,
	runnerID string,
	text string,
) string {
	restored, err := r.deps.Refs.RestoreDurableRefs(ctx, chatID, text)
	if err != nil {
		slog.WarnContext(ctx, "transcript: ingest hook: attachment ref restore",
			"chat_id", chatID, "runner_id", runnerID, "err", err)
		return text
	}
	return restored
}
