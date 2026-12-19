package extension

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

func UseContainmentClock(
	extension *Extension,
	now func() time.Time,
) {
	extension.containment = containment.New(now)
}

func NewDispatcher(
	extension *Extension,
) schedule.Dispatcher {
	return schedule.DispatchFunc(extension.dispatch)
}

func NewProviders(
	extension *Extension,
) contract.InteropProviders {
	return interop.Router(extension.serve)
}

func LeasesOf(
	extension *Extension,
) contract.ProcessLeases {
	return extension.hosts
}

func StartOperation(
	ctx context.Context,
	extension *Extension,
	owner domain.ExtensionID,
) (
	string,
	error,
) {
	return extension.operations.Start(ctx, owner, "space-1", "demo.job", "job", "", "", domain.UserOrigin())
}
