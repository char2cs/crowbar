package extension

import (
	"context"
	"encoding/json"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type PathCover interface {
	CoversPath(
		ctx context.Context,
		owner extension.ID,
		path string,
	) bool
}

func NewPathCover(
	grants *registry.Grants,
	spaces space.Reader,
) PathCover {
	return fsCover{grants: grants, spaces: spaces}
}

type Declared interface {
	Schema(
		owner extension.ID,
		name string,
	) (
		schema json.RawMessage,
		declared bool,
	)
	Owns(
		owner extension.ID,
		panel string,
	) bool
}

func NewDeclarations(
	declared *registry.Registry,
) Declared {
	return declarations{registry: declared}
}

type SpecReader interface {
	Decode(
		manifest []byte,
	) (
		bundle.UnpackSpec,
		error,
	)
}

func NewSpecDecoder() SpecReader {
	return specDecoder(registry.Decode)
}

type IgnoreClearer interface {
	Clear(
		ctx context.Context,
		owner extension.ID,
	) error
}

func NewIgnoreClearer(
	spaces space.Reader,
	lister folder.Lister,
	ignore folder.IgnoreSetter,
) IgnoreClearer {
	return ignoreClearer{spaces: spaces, lister: lister, ignore: ignore}
}

func UseContainmentClock(
	extension *Extension,
	now func() time.Time,
) {
	extension.containment = containment.New(now)
}

func NewDispatcher(
	extension *Extension,
) schedule.Dispatcher {
	return scheduleDispatcher{extension: extension}
}

func NewProviders(
	extension *Extension,
) contract.InteropProviders {
	return providerRouter{extension: extension}
}

func LeasesOf(
	extension *Extension,
) contract.ProcessLeases {
	return extension.hosts
}

func StartOperation(
	ctx context.Context,
	extension *Extension,
	owner extension.ID,
) (
	string,
	error,
) {
	return extension.operations.Start(ctx, owner, "space-1", "demo.job", "job", "", "", origin.User())
}
