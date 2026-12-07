package migration

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	kindPermission  = "permission"
	kindElicitation = "elicitation"
	kindCompaction  = "compaction"
	choiceElicit    = "elicitation"
)

func isMarkerKind(kind string) bool {
	switch kind {
	case ledger.MarkerStopped, ledger.MarkerProviderSwitched, ledger.MarkerModelChanged,
		ledger.MarkerEffortChanged, ledger.MarkerNotification:
		return true
	}
	return false
}

func (c *chatledgerConversion) interruptions(interruptions []ChatledgerLegacyInterruption) {
	for _, in := range interruptions {
		c.interruption(in)
	}
}

func (c *chatledgerConversion) interruption(in ChatledgerLegacyInterruption) {
	g := c.turnOf(in.TurnID, in.At)
	var turnID string
	at, end := in.At, in.At
	if g != nil {
		turnID, at, end = g.id, latest(in.At, g.start), g.end
	}
	switch {
	case in.Kind == kindCompaction:
		c.compaction(in, turnID, at, end)
	case isMarkerKind(in.Kind):
		c.emit(ruleMarker, at, in.Seq, ledger.KindMarker, turnID, "", ledger.Marker{Kind: in.Kind, Detail: in.Detail})
	case in.Kind == kindInferred:
	case in.Kind == kindPermission || in.Kind == kindElicitation:
	default:
		c.skipf("interruption %s: unknown kind %q", in.ID, in.Kind)
	}
}

func (c *chatledgerConversion) compaction(
	in ChatledgerLegacyInterruption,
	turnID string,
	at time.Time,
	end time.Time,
) {
	c.emit(ruleMarker, at, in.Seq, ledger.KindMarker, turnID, "", ledger.Marker{Kind: ledger.MarkerCompactionStarted})
	if in.ResolvedAt != nil {
		end = *in.ResolvedAt
	}
	c.emit(ruleMarker, latest(end, at), in.Seq, ledger.KindMarker, turnID, "", ledger.Marker{Kind: ledger.MarkerCompactionEnded})
}

func (c *chatledgerConversion) choices(choices []ChatledgerLegacyChoice) {
	for _, ch := range choices {
		if ch.ID == "" {
			c.skipf("choice: no id")
			continue
		}
		c.choice(ch)
	}
}

func (c *chatledgerConversion) choice(ch ChatledgerLegacyChoice) {
	g := c.turnOf(ch.TurnID, ch.At)
	var turnID string
	at, end := ch.At, ch.At
	if g != nil {
		turnID, at, end = g.id, latest(ch.At, g.start), g.end
	}
	event := kindPermission
	if ch.Kind == choiceElicit {
		event = kindElicitation
	}
	c.emit(ruleAsk, at, ch.Seq, ledger.KindAsk, turnID, "", ledger.Ask{
		AskID: ch.ID, Event: event, Kind: ch.Kind, PromptID: ch.PromptID, ToolID: ch.ToolID, ToolName: ch.ToolName,
		Title: ch.Title, Question: ch.Question, Mode: ch.Mode, Multi: ch.Multi,
		Options: c.rawJSON(ch.ID, "options", ch.Options), Questions: c.rawJSON(ch.ID, "questions", ch.Questions),
		Schema: c.rawJSON(ch.ID, "schema", ch.Schema),
	})
	resolved := ledger.AskResolved{AskID: ch.ID, Resolution: resolution(ch)}
	if ch.ResolvedAt != nil {
		end = *ch.ResolvedAt
		c.answeredOptions(ch, &resolved)
	}
	c.emit(ruleAsk, latest(end, at), ch.Seq, ledger.KindAskResolved, turnID, "", resolved)
}

func (c *chatledgerConversion) answeredOptions(
	ch ChatledgerLegacyChoice,
	resolved *ledger.AskResolved,
) {
	err := json.Unmarshal([]byte(ch.AnsweredOptionIDs), &resolved.OptionIDs)
	if ch.AnsweredOptionIDs != "" && err != nil {
		c.skipf("choice %s: answered options unreadable: %v", ch.ID, err)
	}
}

func resolution(ch ChatledgerLegacyChoice) string {
	known := []string{ledger.ResolutionAnswered, ledger.ResolutionProceeded, ledger.ResolutionAbandoned}
	if ch.ResolvedAt == nil || !slices.Contains(known, ch.Resolution) {
		return ledger.ResolutionAbandoned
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

const promptAccepted = "accepted"

func settleReason(state string) (
	reason string,
	ok bool,
) {
	switch state {
	case "dispatching", "spawned", "uncertain":
		return ledger.ReasonDaemonRestart, true
	case "failed":
		return ledger.ReasonDeliveryFailed, true
	case "settled":
		return ledger.ReasonNotAcknowledged, true
	}
	return "", false
}

func unsettledWhy(state string) string {
	if state == promptAccepted {
		return "accepted, and no turn holds it"
	}
	return "unknown state " + state
}

func (c *chatledgerConversion) prompts(prompts []ChatledgerLegacyPrompt) {
	for _, p := range prompts {
		if g, ok := c.byID[p.RequestID]; ok && g.head.ID == p.RequestID {
			continue
		}
		reason, ok := settleReason(p.State)
		if !ok {
			c.skipf("prompt %s: %s", p.RequestID, unsettledWhy(p.State))
			continue
		}
		id := turnID(c.chatID, p.RequestID)
		c.emit(rulePrompt, p.CreatedAt, 0, ledger.KindUserMessage, id, "",
			ledger.UserMessage{RequestID: p.RequestID, Text: p.Text, Origin: ledger.OriginCrowbar})
		c.emit(rulePrompt, latest(p.UpdatedAt, p.CreatedAt), 0, ledger.KindPromptSettled, "", "",
			ledger.PromptSettled{RequestID: p.RequestID, Reason: reason})
	}
}

func (c *chatledgerConversion) runners(runners []ChatledgerLegacyRunner) {
	c.adopted = ChatledgerRunnerSet{}
	last := c.latest
	for _, r := range runners {
		at := latest(last, r.StartedAt)
		if at.IsZero() {
			at = time.Unix(0, 0)
		}
		c.emit(ruleRunner, at, 0, ledger.KindRunnerStarted, "", "",
			ledger.RunnerStarted{RunnerID: r.ID, Provider: r.ProviderID})
		c.adopted[r.ID] = true
	}
}
