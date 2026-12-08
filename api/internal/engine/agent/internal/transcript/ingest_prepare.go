package transcript

import (
	"context"
	"log/slog"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	compactStartEvent = "compact_start"
	promptWire        = "prompt"
)

func (r *Ingest) prepare(
	ctx context.Context,
	chatID string,
	frame heldFrame,
	src *RowSource,
) (
	capability model.AnswerCapability,
) {
	agent, ev, runner := frame.agent, frame.ev, frame.runner
	src.Command = agent.Prompts.PromptIsCommand
	src.EndsAtAction = agent.Turns.AnswerEndsAtAction()
	src.OpensTurn = agent.Turns.OpensTurn(ev.Kind)
	if endsText(ev.Kind) && src.EndsAtAction {
		src.Live.Answers = r.drafts.Unrecorded(chatID, runner.ID, "", KindAnswer)
	}
	switch ev.Kind {
	case model.HookUserPrompt:
		src.Prompt = r.promptOf(ctx, chatID, runner, agent, ev.Message)
	case model.HookPermission, model.HookElicitation:
		var ok bool
		capability, ok = agent.Answers.AnswerCapability(ev.Kind)
		src.Answerable = ok && len(frame.raw) <= port.MaxAnswerPayload && !r.deps.Surface.ShowingNativeView(runner.ID)
	case model.HookCompactPre, model.HookCompactPost:
		src.CompactCommand = compactCommand(agent)
		src.Manual = ev.Kind == model.HookCompactPre && r.manual.consume(chatID)
	case model.HookTurnStop, model.HookTurnFailed, model.HookIdle:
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

func (r *Ingest) promptOf(
	ctx context.Context,
	chatID string,
	runner model.Runner,
	agent port.HookAgent,
	text string,
) RowPrompt {
	remainder, injected := r.deps.Prefixes.ConsumeInjectedPrefix(runner.ID, text)
	switch {
	case injected && remainder == "":
		return RowPrompt{}
	case injected:
		text = remainder
	case agent.Prompts.MatchInjectedPrompt(text):
		return RowPrompt{Text: text, Origin: ledger.OriginHarness}
	}
	text = r.restoredRefs(ctx, chatID, runner.ID, text)
	chars, escape := agent.Prompts.PromptLeadingSigils()
	return RowPrompt{Text: r.deps.Sigils.Strip(chars, escape, chatID, text), Origin: ledger.OriginProvider}
}

func (r *Ingest) restoredRefs(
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
