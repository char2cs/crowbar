package processgate

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processport"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const unboundReason = "import called outside a call"

type processGate struct {
	owner  extension.ID
	grants processport.ProcessGrants
	leases processport.ProcessLeases
	denied func(id extension.ID)
}

func NewGate(
	owner extension.ID,
	grants processport.ProcessGrants,
	leases processport.ProcessLeases,
	denied func(id extension.ID),
) Requirer {
	return &processGate{owner: owner, grants: grants, leases: leases, denied: denied}
}

func (g *processGate) Require(
	ctx context.Context,
	capabilities ...registry.Capability,
) (
	call model.Context,
	err error,
) {
	call, found := bound.Bound(ctx)
	if !found {
		return call, fault.Failed{Reason: unboundReason}
	}
	var denial error
	for _, capability := range capabilities {
		err = g.grants.Check(ctx, g.owner, capability)
		if err == nil {
			return call, nil
		}
		if !errors.Is(err, verdict.ErrDenied) {
			return call, err
		}
		denial = preferApproval(denial, err)
	}
	g.denied(g.owner)
	return call, g.settle(ctx, call, denial)
}

func (g *processGate) settle(
	ctx context.Context,
	call model.Context,
	denial error,
) (
	err error,
) {
	if !errors.Is(denial, verdict.ErrNeedsApproval) {
		return denial
	}
	return errors.Join(denial, g.leases.FailCall(ctx, call.TraceID, verdict.Unapproved{Reason: denial.Error()}))
}

func preferApproval(
	held error,
	next error,
) (
	kept error,
) {
	if errors.Is(held, verdict.ErrNeedsApproval) {
		return held
	}
	return next
}
