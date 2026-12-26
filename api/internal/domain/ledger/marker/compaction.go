package marker

import (
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

type Compaction struct {
	open           bool
	providerTurnID string
	turnID         string
	runnerID       string
	detail         string
}

func (c *Compaction) Apply(
	r ledgerrow.Row,
	liveRunnerID string,
) {
	body, err := ledgerrow.DecodeBody[Marker](r)
	if err != nil {
		return
	}
	switch body.Kind {
	case CompactionStarted:
		*c = Compaction{
			open: true, providerTurnID: body.ProviderTurnID, turnID: r.TurnID, runnerID: liveRunnerID, detail: body.Detail,
		}
	case CompactionEnded:
		c.open = false
		if body.ProviderTurnID != "" && body.ProviderTurnID == c.providerTurnID {
			c.providerTurnID = ""
		}
	}
}

func (c Compaction) In(turnID string) bool {
	return c.open && turnID != "" && c.turnID == turnID
}

func (c Compaction) Open() (
	open bool,
	providerTurnID string,
) {
	return c.open, c.providerTurnID
}

func (c Compaction) Detail() string { return c.detail }

func (c Compaction) OutlivedBy(next ledgerrow.Row) bool {
	switch {
	case next.Kind == ledgerrow.KindRunnerStarted:
		return true
	case next.Kind == ledgerrow.KindRunnerExited:
		body, err := ledgerrow.DecodeBody[runner.Exited](next)
		return err == nil && body.RunnerID == c.runnerID
	case next.Kind == ledgerrow.KindTurnStarted && next.Scope == "":
		body, err := ledgerrow.DecodeBody[turn.Started](next)
		return err == nil && (c.providerTurnID == "" || body.ProviderTurnID != c.providerTurnID)
	}
	return false
}
