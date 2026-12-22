package convert

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/dialogue"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacychat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/output"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	ledgermarker "github.com/char2cs/crowbar/api/internal/domain/ledger/marker"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
)

const (
	KindPermission  = "permission"
	KindElicitation = "elicitation"
	KindCompaction  = "compaction"
	ChoiceElicit    = "elicitation"
)

func isMarkerKind(kind string) bool {
	switch kind {
	case ledgermarker.Stopped, ledgermarker.ProviderSwitched, ledgermarker.ModelChanged,
		ledgermarker.EffortChanged, ledgermarker.Notification:
		return true
	}
	return false
}

func (c *chatledgerConversion) interruptions(interruptions []turn.Interruption) {
	for _, in := range interruptions {
		c.interruption(in)
	}
}

func (c *chatledgerConversion) interruption(in turn.Interruption) {
	g := c.turnOf(in.TurnID, in.At)
	var turnID string
	at, end := in.At, in.At
	if g != nil {
		turnID, at, end = g.Id, legacychat.Latest(in.At, g.Start), g.End
	}
	switch {
	case in.Kind == KindCompaction:
		c.compaction(in, turnID, at, end)
	case isMarkerKind(in.Kind):
		c.emit(ruleMarker, at, in.Seq, ledgerrow.KindMarker, turnID, "", ledgermarker.Marker{Kind: in.Kind, Detail: in.Detail})
	case in.Kind == group.KindInferred:
	case in.Kind == KindPermission || in.Kind == KindElicitation:
	default:
		c.skipf("interruption %s: unknown kind %q", in.ID, in.Kind)
	}
}

func (c *chatledgerConversion) compaction(
	in turn.Interruption,
	turnID string,
	at time.Time,
	end time.Time,
) {
	c.emit(ruleMarker, at, in.Seq, ledgerrow.KindMarker, turnID, "", ledgermarker.Marker{Kind: ledgermarker.CompactionStarted})
	if in.ResolvedAt != nil {
		end = *in.ResolvedAt
	}
	c.emit(ruleMarker, legacychat.Latest(end, at), in.Seq, ledgerrow.KindMarker, turnID, "", ledgermarker.Marker{Kind: ledgermarker.CompactionEnded})
}

func (c *chatledgerConversion) choices(choices []dialogue.Choice) {
	for _, ch := range choices {
		if ch.ID == "" {
			c.skipf("choice: no id")
			continue
		}
		c.choice(ch)
	}
}

func (c *chatledgerConversion) choice(ch dialogue.Choice) {
	g := c.turnOf(ch.TurnID, ch.At)
	var turnID string
	at, end := ch.At, ch.At
	if g != nil {
		turnID, at, end = g.Id, legacychat.Latest(ch.At, g.Start), g.End
	}
	event := KindPermission
	if ch.Kind == ChoiceElicit {
		event = KindElicitation
	}
	c.emit(ruleAsk, at, ch.Seq, ledgerrow.KindAsk, turnID, "", ask.Ask{
		AskID: ch.ID, Event: event, Kind: ch.Kind, PromptID: ch.PromptID, ToolID: ch.ToolID, ToolName: ch.ToolName,
		Title: ch.Title, Question: ch.Question, Mode: ch.Mode, Multi: ch.Multi,
		Options: c.rawJSON(ch.ID, "options", ch.Options), Questions: c.rawJSON(ch.ID, "questions", ch.Questions),
		Schema: c.rawJSON(ch.ID, "schema", ch.Schema),
	})
	resolved := ask.Resolved{AskID: ch.ID, Resolution: resolution(ch)}
	if ch.ResolvedAt != nil {
		end = *ch.ResolvedAt
		c.answeredOptions(ch, &resolved)
	}
	c.emit(ruleAsk, legacychat.Latest(end, at), ch.Seq, ledgerrow.KindAskResolved, turnID, "", resolved)
}

func (c *chatledgerConversion) answeredOptions(
	ch dialogue.Choice,
	resolved *ask.Resolved,
) {
	err := json.Unmarshal([]byte(ch.AnsweredOptionIDs), &resolved.OptionIDs)
	if ch.AnsweredOptionIDs != "" && err != nil {
		c.skipf("choice %s: answered options unreadable: %v", ch.ID, err)
	}
}

func resolution(ch dialogue.Choice) string {
	known := []string{ask.ResolutionAnswered, ask.ResolutionProceeded, ask.ResolutionAbandoned}
	if ch.ResolvedAt == nil || !slices.Contains(known, ch.Resolution) {
		return ask.ResolutionAbandoned
	}
	return ch.Resolution
}

func (c *chatledgerConversion) rawJSON(
	choiceID string,
	column string,
	s string,
) json.RawMessage {
	if s == "" || s == "null" {
		return nil
	}
	if !json.Valid([]byte(s)) {
		c.skipf("choice %s: %s unreadable", choiceID, column)
		return nil
	}
	return json.RawMessage(s)
}

const PromptAccepted = "accepted"

func settleReason(state string) (
	reason string,
	ok bool,
) {
	switch state {
	case "dispatching", "spawned", "uncertain":
		return ledgerprompt.ReasonDaemonRestart, true
	case "failed":
		return ledgerprompt.ReasonDeliveryFailed, true
	case "settled":
		return ledgerprompt.ReasonNotAcknowledged, true
	}
	return "", false
}

func unsettledWhy(state string) string {
	if state == PromptAccepted {
		return "accepted, and no turn holds it"
	}
	return "unknown state " + state
}

func (c *chatledgerConversion) prompts(prompts []dialogue.Prompt) {
	for _, p := range prompts {
		if g, ok := c.byID[p.RequestID]; ok && g.Head.ID == p.RequestID {
			continue
		}
		reason, ok := settleReason(p.State)
		if !ok {
			c.skipf("prompt %s: %s", p.RequestID, unsettledWhy(p.State))
			continue
		}
		id := TurnID(c.chatID, p.RequestID)
		c.emit(rulePrompt, p.CreatedAt, 0, ledgerrow.KindUserMessage, id, "",
			ledgerprompt.UserMessage{RequestID: p.RequestID, Text: p.Text, Origin: ledgerprompt.OriginCrowbar})
		c.emit(rulePrompt, legacychat.Latest(p.UpdatedAt, p.CreatedAt), 0, ledgerrow.KindPromptSettled, "", "",
			ledgerprompt.Settled{RequestID: p.RequestID, Reason: reason})
	}
}

func (c *chatledgerConversion) runners(runners []dialogue.Runner) {
	c.adopted = output.RunnerSet{}
	last := c.latest
	for _, r := range runners {
		at := legacychat.Latest(last, r.StartedAt)
		if at.IsZero() {
			at = time.Unix(0, 0)
		}
		c.emit(ruleRunner, at, 0, ledgerrow.KindRunnerStarted, "", "",
			runner.Started{RunnerID: r.ID, Provider: r.ProviderID})
		c.adopted[r.ID] = true
	}
}
