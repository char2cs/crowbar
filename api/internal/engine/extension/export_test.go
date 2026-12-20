package extension

import (
	"context"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

func UseContainmentClock(
	ext Extension,
	now func() time.Time,
) {
	ext.(*extension).containment = containment.New(now)
}

func NewDispatcher(
	ext Extension,
) schedule.Dispatcher {
	return schedule.DispatchFunc(ext.(*extension).dispatch)
}

func NewProviders(
	ext Extension,
) contract.InteropProviders {
	return interop.Router(ext.(*extension).serve)
}

func LeasesOf(
	ext Extension,
) contract.ProcessLeases {
	return ext.(*extension).hosts
}

func StartOperation(
	ctx context.Context,
	ext Extension,
	owner domainextension.ID,
) (
	string,
	error,
) {
	return ext.(*extension).operations.Start(ctx, owner, "space-1", "demo.job", "job", "", "", origin.User())
}
