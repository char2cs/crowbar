package prompt

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"

	"github.com/google/uuid"
)

func (p *Prompt) record(
	ctx context.Context,
	entry Entry,
) (
	note string,
	err error,
) {
	_, _, err = p.deps.Ledger.Do(
		ctx,
		entry.ThreadID,
		func(
			st transcript.AliasLedgerState,
		) (
			[]transcript.AliasLedgerRow,
			error,
		) {
			row, err := admitEntry(ctx, st, entry)
			if err != nil {
				return nil, err
			}
			note = st.MoveNote()
			return []transcript.AliasLedgerRow{row}, nil
		},
	)
	if err != nil {
		return "", fmt.Errorf("prompt: send: record: %w", err)
	}
	return note, nil
}

func admitEntry(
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
		return ErrMoving
	}
	return nil
}

func requireFresh(
	st transcript.AliasLedgerState,
	entry Entry,
) error {
	_, replay, err := priorPrompt(st, entry.RequestID, entry.Text)
	if err != nil {
		return err
	}
	if replay {
		return ErrRequestIDConflict
	}
	if entry.Delivery != transcript.LedgerDeliveryType && len(st.PendingPrompts()) > 0 {
		return ErrBusy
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
