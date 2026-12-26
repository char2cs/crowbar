package modellist

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type Models interface {
	Probe(
		ctx context.Context,
		d *descriptor.Descriptor,
		opts spawn.ProbeOptions,
	) (
		found []modelshape.Shape,
		err error,
	)
	Fingerprint(cmd string) string
}
