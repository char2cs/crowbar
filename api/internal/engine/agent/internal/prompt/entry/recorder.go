package entry

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Recorder struct {
	ledger port.Ledger
}

func NewRecorder(
	ledger port.Ledger,
) *Recorder {
	return &Recorder{ledger: ledger}
}

func (r *Recorder) Record(
	ctx context.Context,
	entry Entry,
) (
	note string,
	err error,
) {
	_, _, err = r.ledger.Do(
		ctx,
		entry.ThreadID,
		func(
			st transcript.AliasLedgerState,
		) (
			[]transcript.AliasLedgerRow,
			error,
		) {
			row, err := admit(ctx, st, entry)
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
