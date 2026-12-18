package extension

import (
	"context"
	"encoding/json"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/cover"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type PathCover interface {
	CoversPath(
		ctx context.Context,
		owner domain.ExtensionID,
		path string,
	) bool
}

func NewPathCover(
	grants *registry.Grants,
	spaces port.SpaceReader,
) PathCover {
	return cover.Cover{Grants: grants, Spaces: spaces}
}

type Declared interface {
	Schema(
		owner domain.ExtensionID,
		name string,
	) (
		schema json.RawMessage,
		declared bool,
	)
	Owns(
		owner domain.ExtensionID,
		panel string,
	) bool
}

func NewDeclarations(
	declared *registry.Registry,
) Declared {
	return declaration.Declared{Registry: declared}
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
	return declaration.Decoder(registry.Decode)
}

type IgnoreClearer interface {
	Clear(
		ctx context.Context,
		owner domain.ExtensionID,
	) error
}

func NewIgnoreClearer(
	spaces port.SpaceReader,
	lister port.FolderLister,
	ignore port.IgnoreSetter,
) IgnoreClearer {
	return space.Clearer{Spaces: spaces, Lister: lister, Ignore: ignore}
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
	owner domain.ExtensionID,
) (
	string,
	error,
) {
	return extension.operations.Start(ctx, owner, "space-1", "demo.job", "job", "", "", domain.UserOrigin())
}
