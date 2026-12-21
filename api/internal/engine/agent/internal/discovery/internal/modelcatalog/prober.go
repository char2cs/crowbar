package modelcatalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type Prober interface {
	Probe(
		ctx context.Context,
		d *descriptor.Descriptor,
		opts spawn.ProbeOptions,
	) (
		found []modelshape.Shape,
		err error,
	)
	ProbeManifest(
		ctx context.Context,
		d *descriptor.Descriptor,
		embedded []byte,
		home string,
		policy manifest.Policy,
	) (
		[]modelshape.Shape,
		error,
	)
	Fingerprint(cmd string) string
}

type ManifestMapper func(manifest.Doc, *descriptor.Descriptor) []modelshape.Shape

type PolicySource func(context.Context) manifest.Policy
