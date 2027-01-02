package slashprobe

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slash"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type Prober interface {
	Probe(
		ctx context.Context,
		d *descriptor.Descriptor,
		opts spawn.ProbeOptions,
	) (
		slash.Catalog,
		error,
	)
	Declared(
		d *descriptor.Descriptor,
		cwd string,
	) slash.Catalog
}
