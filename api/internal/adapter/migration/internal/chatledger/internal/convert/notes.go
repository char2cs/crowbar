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
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

const (
	KindPermission  = "permission"
	KindElicitation = "elicitation"
	KindCompaction  = "compaction"
	ChoiceElicit    = "elicitation"
)

func isMarkerKind(kind string) bool {
	switch kind {
	case ledger.MarkerStopped, ledger.MarkerProviderSwitched, ledger.MarkerModelChanged,
		ledger.MarkerEffortChanged, ledger.MarkerNotification:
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
		c.emit(ruleMarker, at, in.Seq, ledger.KindMarker, turnID, "", ledger.Marker{Kind: in.Kind, Detail: in.Detail})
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
	c.emit(ruleMarker, at, in.Seq, ledger.KindMarker, turnID, "", ledger.Marker{Kind: ledger.MarkerCompactionStarted})
	if in.ResolvedAt != nil {
		end = *in.ResolvedAt
	}
	c.emit(ruleMarker, legacychat.Latest(end, at), in.Seq, ledger.KindMarker, turnID, "", ledger.Marker{Kind: ledger.MarkerCompactionEnded})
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
	c.emit(ruleAsk, legacychat.Latest(end, at), ch.Seq, ledger.KindAskResolved, turnID, "", resolved)
}

func (c *chatledgerConversion) answeredOptions(
	ch dialogue.Choice,
	resolved *ledger.AskResolved,
) {
	err := json.Unmarshal([]byte(ch.AnsweredOptionIDs), &resolved.OptionIDs)
	if ch.AnsweredOptionIDs != "" && err != nil {
		c.skipf("choice %s: answered options unreadable: %v", ch.ID, err)
	}
}

func resolution(ch dialogue.Choice) string {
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

const PromptAccepted = "accepted"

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
		c.emit(rulePrompt, p.CreatedAt, 0, ledger.KindUserMessage, id, "",
			ledger.UserMessage{RequestID: p.RequestID, Text: p.Text, Origin: ledger.OriginCrowbar})
		c.emit(rulePrompt, legacychat.Latest(p.UpdatedAt, p.CreatedAt), 0, ledger.KindPromptSettled, "", "",
			ledger.PromptSettled{RequestID: p.RequestID, Reason: reason})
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
		c.emit(ruleRunner, at, 0, ledger.KindRunnerStarted, "", "",
			ledger.RunnerStarted{RunnerID: r.ID, Provider: r.ProviderID})
		c.adopted[r.ID] = true
	}
}
