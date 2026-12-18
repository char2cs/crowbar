package prompt

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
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
			st ledger.State,
		) (
			[]ledger.Row,
			error,
		) {
			row, err := admitEntry(ctx, st, entry)
			if err != nil {
				return nil, err
			}
			note = st.MoveNote()
			return []ledger.Row{row}, nil
		},
	)
	if err != nil {
		return "", fmt.Errorf("prompt: send: record: %w", err)
	}
	return note, nil
}

func admitEntry(
	ctx context.Context,
	st ledger.State,
	entry Entry,
) (
	row ledger.Row,
	err error,
) {
	if entry.Admit != nil {
		if err = entry.Admit(st); err != nil {
			return ledger.Row{}, err
		}
	}
	if err = requireNoReadyMove(st); err != nil {
		return ledger.Row{}, err
	}
	if err = requireFresh(st, entry); err != nil {
		return ledger.Row{}, err
	}
	dispatch := entry.Dispatch
	if dispatch == entry.Text {
		dispatch = ""
	}
	return ledger.NewRow(ledger.KindUserMessage, uuid.NewString(), "", ledger.UserMessage{
		RequestID: entry.RequestID,
		Text:      entry.Text,
		Origin:    ledger.OriginCrowbar,
		Delivery:  entry.Delivery,
		RunnerID:  entry.Carrier,
		Dispatch:  dispatch,
		RetryOf:   refusedRetry(st, model.PromptRetryOf(ctx)),
	})
}

func requireNoReadyMove(
	st ledger.State,
) error {
	if _, ready := st.MoveReady(); ready {
		return ErrMoving
	}
	return nil
}

func requireFresh(
	st ledger.State,
	entry Entry,
) error {
	_, replay, err := priorPrompt(st, entry.RequestID, entry.Text)
	if err != nil {
		return err
	}
	if replay {
		return ErrRequestIDConflict
	}
	if entry.Delivery != ledger.DeliveryType && len(st.PendingPrompts()) > 0 {
		return ErrBusy
	}
	return nil
}

func refusedRetry(
	st ledger.State,
	retryOf string,
) string {
	prior, ok := st.Receipt(retryOf)
	if retryOf == "" || !ok {
		return ""
	}
	if prior.Status != ledger.PromptStatusSettled || prior.Consumed {
		return ""
	}
	return retryOf
}
