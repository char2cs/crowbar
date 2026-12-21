package manifestdoc

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
)

type Manifests interface {
	ProbeManifest(
		ctx context.Context,
		d *descriptor.Descriptor,
		embedded []byte,
		homeDir string,
		policy manifest.Policy,
	) (
		[]modelshape.Shape,
		error,
	)
	MapManifestDoc(
		doc manifest.Doc,
		d *descriptor.Descriptor,
	) []modelshape.Shape
}
