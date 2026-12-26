package turn

import (
	"slices"
	"strings"
	"unicode"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelprompt "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"
)

func pendingFor(
	st modelledger.State,
	src ingest.Source,
) (
	modelprompt.Prompt,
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
	return modelprompt.Prompt{}, false
}

func receivedFor(
	st modelledger.State,
	src ingest.Source,
) []modelprompt.Prompt {
	if pending, ok := pendingFor(st, src); ok {
		return []modelprompt.Prompt{pending}
	}
	rest := strings.TrimSpace(src.Prompt.Text)
	var run []modelprompt.Prompt
	for _, pending := range st.PendingPrompts() {
		if pending.RunnerID != src.RunnerID || pending.Delivery != modelprompt.DeliveryType {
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
	st modelledger.State,
	taken []modelprompt.Prompt,
) (
	[]modelledger.Row,
	error,
) {
	if len(taken) == 0 {
		return nil, nil
	}
	return modelprompt.SettleConsumed(st, func(other modelprompt.Prompt) bool {
		return slices.ContainsFunc(taken, func(prompt modelprompt.Prompt) bool {
			return prompt.RequestID == other.RequestID
		})
	}, ledgerprompt.ReasonJoinedTurn)
}

func handOver(
	st modelledger.State,
	src ingest.Source,
) (
	[]modelledger.Row,
	error,
) {
	if !awaitsWords(st, src) {
		return nil, nil
	}
	return settleJoined(st, receivedFor(st, src))
}

func awaitsWords(
	st modelledger.State,
	src ingest.Source,
) bool {
	if src.Prompt.Origin != ledgerprompt.OriginProvider || src.Prompt.Text == "" {
		return false
	}
	return len(receivedFor(st, src)) > 0
}
