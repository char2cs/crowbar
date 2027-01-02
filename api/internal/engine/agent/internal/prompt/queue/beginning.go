package queue

import (
	"cmp"
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

func (q *queuing) Begin(
	ctx context.Context,
	threadID string,
	requestID string,
	text string,
) error {
	st, err := q.deps.Ledger.State(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: begin: %w", err)
	}
	if st.Queue().IsWithdrawn(requestID) {
		return nil
	}
	requestID, retryOf := freshID(st, requestID)
	_, err = q.deps.Deliver(submission.WithRetryOf(ctx, retryOf), threadID, text, requestID, "", nil)
	if err != nil {
		return fmt.Errorf("prompt: begin: %w", err)
	}
	return nil
}

func freshID(
	st ledger.State,
	requestID string,
) (
	fresh string,
	retryOf string,
) {
	receipt, sent := st.Receipt(requestID)
	if sent && receipt.Failed() {
		return uuid.NewString(), requestID
	}
	return cmp.Or(requestID, uuid.NewString()), ""
}
