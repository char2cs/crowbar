package turn

import (
	"slices"
	"strings"
	"unicode"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
)

func pendingFor(
	st ledger.State,
	src row.Source,
) (
	ledger.Prompt,
	bool,
) {
	for _, pending := range st.PendingPrompts() {
		otherWords := src.Prompt.Text != "" && pending.Text != src.Prompt.Text
		otherRunner := pending.RunnerID != "" && pending.RunnerID != src.RunnerID
		if otherWords || otherRunner {
			continue
		}
		return pending, true
	}
	return ledger.Prompt{}, false
}

func receivedFor(
	st ledger.State,
	src row.Source,
) []ledger.Prompt {
	if pending, ok := pendingFor(st, src); ok {
		return []ledger.Prompt{pending}
	}
	rest := strings.TrimSpace(src.Prompt.Text)
	var run []ledger.Prompt
	for _, pending := range st.PendingPrompts() {
		if pending.RunnerID != src.RunnerID || pending.Delivery != ledger.DeliveryType {
			continue
		}
		text := strings.TrimSpace(pending.Text)
		continues := rest != "" && text != "" && strings.HasPrefix(rest, text)
		if !continues {
			break
		}
		run = append(run, pending)
		if rest = strings.TrimLeftFunc(rest[len(text):], unicode.IsSpace); rest == "" {
			return run
		}
	}
	return nil
}

func settleJoined(
	st ledger.State,
	taken []ledger.Prompt,
) (
	[]ledger.Row,
	error,
) {
	if len(taken) == 0 {
		return nil, nil
	}
	return ledger.SettleConsumed(st, func(other ledger.Prompt) bool {
		return slices.ContainsFunc(taken, func(prompt ledger.Prompt) bool {
			return prompt.RequestID == other.RequestID
		})
	}, ledger.ReasonJoinedTurn)
}

func handOver(
	st ledger.State,
	src row.Source,
) (
	[]ledger.Row,
	error,
) {
	if !awaitsWords(st, src) {
		return nil, nil
	}
	return settleJoined(st, receivedFor(st, src))
}

func awaitsWords(
	st ledger.State,
	src row.Source,
) bool {
	if src.Prompt.Origin != ledger.OriginProvider || src.Prompt.Text == "" {
		return false
	}
	return len(receivedFor(st, src)) > 0
}
