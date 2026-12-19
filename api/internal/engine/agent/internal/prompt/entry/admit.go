package entry

import (
	"context"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func admit(
	ctx context.Context,
	st transcript.AliasLedgerState,
	entry Entry,
) (
	row transcript.AliasLedgerRow,
	err error,
) {
	if entry.Admit != nil {
		if err = entry.Admit(st); err != nil {
			return transcript.AliasLedgerRow{}, err
		}
	}
	if err = requireNoReadyMove(st); err != nil {
		return transcript.AliasLedgerRow{}, err
	}
	if err = requireFresh(st, entry); err != nil {
		return transcript.AliasLedgerRow{}, err
	}
	dispatch := entry.Dispatch
	if dispatch == entry.Text {
		dispatch = ""
	}
	return transcript.LedgerNewRow(transcript.LedgerKindUserMessage, uuid.NewString(), "", transcript.AliasLedgerUserMessage{
		RequestID: entry.RequestID,
		Text:      entry.Text,
		Origin:    transcript.LedgerOriginCrowbar,
		Delivery:  entry.Delivery,
		RunnerID:  entry.Carrier,
		Dispatch:  dispatch,
		RetryOf:   refusedRetry(st, submission.RetryOf(ctx)),
	})
}

func requireNoReadyMove(
	st transcript.AliasLedgerState,
) error {
	if _, ready := st.MoveReady(); ready {
		return refusal.ErrMoving
	}
	return nil
}

func requireFresh(
	st transcript.AliasLedgerState,
	entry Entry,
) error {
	_, replay, err := Prior(st, entry.RequestID, entry.Text)
	if err != nil {
		return err
	}
	if replay {
		return refusal.ErrRequestIDConflict
	}
	if entry.Delivery != transcript.LedgerDeliveryType && len(st.PendingPrompts()) > 0 {
		return refusal.ErrBusy
	}
	return nil
}

func refusedRetry(
	st transcript.AliasLedgerState,
	retryOf string,
) string {
	prior, ok := st.Receipt(retryOf)
	if retryOf == "" || !ok {
		return ""
	}
	if prior.Status != transcript.LedgerPromptStatusSettled || prior.Consumed {
		return ""
	}
	return retryOf
}
