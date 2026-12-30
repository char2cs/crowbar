package startup

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Ports struct {
	Home      string
	Logger    *slog.Logger
	Leftovers interface {
		Recover() error
	}
	Records interface {
		List(
			ctx context.Context,
		) (
			[]*registry.Record,
			error,
		)

		Explain(
			id extension.ID,
			reason string,
		)
	}
	Failing interface {
		Fail(
			ctx context.Context,
			id extension.ID,
			reason string,
		) error
	}
	Marking interface {
		MarkBundled(
			ctx context.Context,
			id extension.ID,
		) error

		ReleaseBundled(
			ctx context.Context,
			id extension.ID,
		) error
	}
	Installer func(
		listed extension.ID,
	) seed.Installer
	Enroller seed.Enroller
	Bundled  bundle.Bundle
	Declare  func(
		ctx context.Context,
		id extension.ID,
	) error
	Live func(
		ctx context.Context,
		id extension.ID,
	) error
}
