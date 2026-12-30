package entry

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type recording struct {
	store ledgerport.Ledger
	seals Seals
}

func NewRecorder(
	store ledgerport.Ledger,
	seals Seals,
) Recorder {
	return &recording{store: store, seals: seals}
}

func (r *recording) Record(
	ctx context.Context,
	entry ledger.Entry,
) (
	note string,
	err error,
) {
	_, _, err = r.store.Do(
		ctx,
		entry.ThreadID,
		func(
			st ledger.State,
		) (
			[]ledger.Row,
			error,
		) {
			if r.seals.Sealed(entry.ThreadID) {
				return nil, submission.ErrRemoving
			}
			row, err := admit(ctx, st, entry)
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

func admit(
	ctx context.Context,
	st ledger.State,
	entry ledger.Entry,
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
	return ledger.NewRow(ledger.KindUserMessage, uuid.NewString(), "", prompt.UserMessage{
		RequestID: entry.RequestID,
		Text:      entry.Text,
		Origin:    prompt.OriginCrowbar,
		Delivery:  entry.Delivery,
		RunnerID:  entry.Carrier,
		Dispatch:  dispatch,
		RetryOf:   refusedRetry(st, submission.RetryOf(ctx)),
		Sender:    submission.SenderOf(ctx),
	})
}

func requireNoReadyMove(
	st ledger.State,
) error {
	if _, ready := st.MoveReady(); ready {
		return submission.ErrMoving
	}
	return nil
}

func requireFresh(
	st ledger.State,
	entry ledger.Entry,
) error {
	_, replay, err := Prior(st, entry.RequestID, entry.Text)
	if err != nil {
		return err
	}
	if replay {
		return submission.ErrRequestIDConflict
	}
	if entry.Delivery != prompt.DeliveryType && len(st.PendingPrompts()) > 0 {
		return submission.ErrBusy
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
	if prior.Status != prompt.StatusSettled || prior.Consumed {
		return ""
	}
	return retryOf
}
