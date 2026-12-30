package settle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type haltedSettling struct {
	store ledgerport.Ledger
	cause string
}

func NewHalted(
	store ledgerport.Ledger,
	cause string,
) Stale {
	return &haltedSettling{store: store, cause: cause}
}

func (s *haltedSettling) Settle(
	ctx context.Context,
	threadID string,
) error {
	_, _, err := s.store.Do(ctx, threadID, func(
		st ledger.State,
	) (
		[]ledger.Row,
		error,
	) {
		return runner.Halt(st, "", s.cause)
	})
	if err != nil {
		return fmt.Errorf("lifecycle: settle halted work: %w", err)
	}
	return nil
}
