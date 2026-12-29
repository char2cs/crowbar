package transcript

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/admission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/commit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/holdback"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/event/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/mapper/stop"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
	answerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

func (r *ingester) Commit(
	ctx context.Context,
	chatID string,
	runnerID string,
	ev canonical.Event,
	src ingest.Source,
	refs ingest.Refs,
	asked answerport.Prompt,
) (
	fx ingest.Effects,
	held answerport.Waiter,
	err error,
) {
	var done commit.IngestCommitted
	err = r.attempt(runnerID, ev, src, func(with ingest.Source) (err error) {
		done, err = r.write(ctx, chatID, ev, with, refs, asked)
		return err
	})
	if err != nil {
		return ingest.Effects{}, nil, err
	}
	r.settle(ctx, chatID, runnerID, ev, done)
	return done.Fx, done.Held, nil
}

func (r *ingester) write(
	ctx context.Context,
	chatID string,
	ev canonical.Event,
	src ingest.Source,
	refs ingest.Refs,
	asked answerport.Prompt,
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
		rows, done.Fx, err = mapper.Map(st, ev, src, refs)
		done.Fx.Bound = turn.BoundScope(rows)
		if err == nil && done.Fx.HoldAsk != "" {
			done.Held = r.hold(asked, done.Fx.HoldAsk)
		}
		return rows, err
	})
	switch {
	case done.Held == nil:
		return done, err
	case err != nil:
		done.Held.Withdraw()
		return commit.IngestCommitted{}, err
	}
	done.Held.Keep()
	return done, nil
}

func (r *ingester) hold(
	asked answerport.Prompt,
	choiceID string,
) answerport.Delivery {
	asked.ChoiceID = choiceID
	asked.Raw = slices.Clone(asked.Raw)
	return r.deps.Answers.Hold(asked)
}

func (r *ingester) attempt(
	runnerID string,
	ev canonical.Event,
	src ingest.Source,
	write func(ingest.Source) error,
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

func (r *ingester) settle(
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
	if !admission.StartingSubagent(done.After) {
		r.settleUnclaimed(ctx, chatID, r.releasing.Release(chatID))
	}
	if fx.Unbound != "" {
		slog.WarnContext(ctx, "transcript: ingest hook: an ask's input names none of its tool's open calls",
			"chat_id", chatID, "tool_name", ev.Choice.ToolName, "ask_id", fx.Unbound)
	}
}

func (r *ingester) rename(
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

func (r *ingester) prepare(
	ctx context.Context,
	chatID string,
	frame holdback.Frame,
	src *ingest.Source,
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
		src.Answerable = ok && len(frame.Raw) <= answerport.MaxAnswerPayload && !r.deps.Surface.ShowingNativeView(runner.ID)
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

func (r *ingester) promptOf(
	ctx context.Context,
	chatID string,
	runner model.Runner,
	agent port.HookAgent,
	text string,
) ingest.Prompt {
	remainder, injected := r.deps.Prefixes.ConsumeInjectedPrefix(runner.ID, text)
	switch {
	case injected && remainder == "":
		return ingest.Prompt{}
	case injected:
		text = remainder
	case agent.Prompts.MatchInjectedPrompt(text):
		return ingest.Prompt{Text: text, Origin: ledgerprompt.OriginHarness}
	}
	text = r.restoredRefs(ctx, chatID, runner.ID, text)
	chars, escape := agent.Prompts.PromptLeadingSigils()
	return ingest.Prompt{Text: r.deps.Sigils.Strip(chars, escape, chatID, text), Origin: ledgerprompt.OriginProvider}
}

func (r *ingester) restoredRefs(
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
