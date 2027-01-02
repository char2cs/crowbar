package turn

import (
	"cmp"
	"slices"
	"strings"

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

func takenBy(
	st modelledger.State,
	src ingest.Source,
) []modelprompt.Prompt {
	if taken := receivedFor(st, src); len(taken) > 0 {
		return taken
	}
	heard := unspaced(src.Prompt.Text)
	for _, joined := range st.JoinedPrompts() {
		if joined.RunnerID == src.RunnerID && unspaced(joined.Text) == heard {
			return []modelprompt.Prompt{joined}
		}
	}
	if again, late := lateCopy(st, src); late {
		sent, _ := st.Receipt(again.RetryOf)
		return []modelprompt.Prompt{sent}
	}
	return nil
}

func settleRunBefore(
	st modelledger.State,
	src ingest.Source,
	opening modelprompt.Prompt,
) (
	[]modelledger.Row,
	error,
) {
	return modelprompt.SettleConsumed(st, func(pending modelprompt.Prompt) bool {
		ahead := pending.RunnerID == src.RunnerID && pending.At.Before(opening.At)
		command := src.Command != nil && src.Command(cmp.Or(pending.Dispatch, pending.Text))
		return ahead && command
	}, ledgerprompt.ReasonProviderBuiltin)
}

func receivedFor(
	st modelledger.State,
	src ingest.Source,
) []modelprompt.Prompt {
	if pending, ok := pendingFor(st, src); ok {
		return []modelprompt.Prompt{pending}
	}
	rest := unspaced(src.Prompt.Text)
	var run []modelprompt.Prompt
	for _, pending := range st.PendingPrompts() {
		if pending.RunnerID != src.RunnerID || pending.Delivery != modelprompt.DeliveryType {
			continue
		}
		text := unspaced(pending.Text)
		continues := rest != "" && text != "" && strings.HasPrefix(rest, text)
		if !continues && len(run) == 0 {
			continue
		}
		if !continues {
			break
		}
		run = append(run, pending)
		if rest = rest[len(text):]; rest == "" {
			return run
		}
	}
	return nil
}

func unspaced(
	text string,
) string {
	return strings.Join(strings.Fields(text), "")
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
	rows, err := settleJoined(st, receivedFor(st, src))
	if len(rows) > 0 || err != nil {
		return rows, err
	}
	return joinLate(st, src)
}

func awaitsWords(
	st modelledger.State,
	src ingest.Source,
) bool {
	if src.Prompt.Origin != ledgerprompt.OriginProvider || src.Prompt.Text == "" {
		return false
	}
	_, late := lateCopy(st, src)
	return late || len(receivedFor(st, src)) > 0
}
