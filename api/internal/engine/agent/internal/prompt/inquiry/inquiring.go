package inquiry

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type inquiring struct {
	flights *Flights
	ledger  ledger.Ledger
}

func New(
	flights *Flights,
	held ledger.Ledger,
) Inquirer {
	return &inquiring{flights: flights, ledger: held}
}

func (i *inquiring) Outcomes(
	ctx context.Context,
	threadID string,
	requestIDs []string,
) (
	outcomes map[string]prompt.Outcome,
	err error,
) {
	for _, requestID := range requestIDs {
		if err = i.flights.Land(ctx, threadID, requestID); err != nil {
			return nil, fmt.Errorf("prompt: outcomes: %s is still on its way: %w", requestID, err)
		}
	}
	st, err := i.ledger.State(ctx, threadID)
	if err != nil {
		return nil, fmt.Errorf("prompt: outcomes: %w", err)
	}
	outcomes = make(map[string]prompt.Outcome, len(requestIDs))
	for _, requestID := range requestIDs {
		outcomes[requestID] = st.Outcome(requestID)
	}
	return outcomes, nil
}
