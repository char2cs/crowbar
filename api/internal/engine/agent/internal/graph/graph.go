package graph

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/claim"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/seal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func Build(
	ctx context.Context,
	ports port.Set,
	records *store.Store,
) (
	built *Built,
	err error,
) {
	built = &Built{
		Records:    records,
		Desk:       answer.NewDesk(ports.Ledger, ports.Now, ports.AnswerAfter),
		Sigils:     typed.NewMarks(),
		Injections: injection.NewRegistry(),
		Claims:     claim.New(ports.ClaimCancellations, exclusion.NewLocks(), records),
		Seals:      seal.NewBook(),
	}
	linkSubstrate(ports, built)
	linkIngest(ctx, ports, built)
	if err := linkRunner(ports, built); err != nil {
		return nil, fmt.Errorf("agent: graph: %w", err)
	}
	linkDelivery(ports, built)
	return built, nil
}
