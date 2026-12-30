package running

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/exporter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
)

type Instances interface {
	Exports(
		ctx context.Context,
		id extension.ID,
		delivery host.Route,
		run host.Runner,
	) (
		exports exporter.Exports,
		err error,
	)
	Opener(
		ctx context.Context,
		id extension.ID,
	) (
		opener instance.Opener,
		err error,
	)
	Serve(
		ctx context.Context,
		provider extension.ID,
		lane interopport.InteropLane,
		iface string,
		function string,
		args string,
		built model.Context,
		chain bound.ContextChain,
	) (
		result string,
		err error,
	)
}
