package source

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
)

type ManifestMapper func(
	doc manifest.Doc,
	d *descriptor.Descriptor,
) []modelshape.Shape
