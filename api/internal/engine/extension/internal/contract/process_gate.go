package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const unboundReason = "import called outside a call"

type ProcessGate struct {
	owner  domain.ExtensionID
	grants ProcessGrants
	leases ProcessLeases
}

func NewProcessGate(
	owner domain.ExtensionID,
	grants ProcessGrants,
	leases ProcessLeases,
) *ProcessGate {
	return &ProcessGate{owner: owner, grants: grants, leases: leases}
}

func (g *ProcessGate) Require(
	ctx context.Context,
	capabilities ...registry.Capability,
) (
	call model.Context,
	err error,
) {
	call, found := Bound(ctx)
	if !found {
		return call, model.Failed{Reason: unboundReason}
	}
	var denial error
	for _, capability := range capabilities {
		err = g.grants.Check(ctx, g.owner, capability)
		if err == nil {
			return call, nil
		}
		if !errors.Is(err, model.ErrDenied) {
			return call, err
		}
		denial = preferApproval(denial, err)
	}
	return call, g.settle(ctx, call, denial)
}

func (g *ProcessGate) settle(
	ctx context.Context,
	call model.Context,
	denial error,
) (
	err error,
) {
	if !errors.Is(denial, model.ErrNeedsApproval) {
		return denial
	}
	return errors.Join(denial, g.leases.FailCall(ctx, call.TraceID, denial.Error()))
}

func preferApproval(
	held error,
	next error,
) (
	kept error,
) {
	if errors.Is(held, model.ErrNeedsApproval) {
		return held
	}
	return next
}
