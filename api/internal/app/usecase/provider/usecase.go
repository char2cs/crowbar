package provider

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/catalog"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/descriptor"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/manifest"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/selection"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
)

type Usecase struct {
	Catalog     catalog.Catalog
	Selection   selection.Selection
	Manifest    manifest.Manifest
	Descriptors descriptor.Descriptors
	Slash       slash.Slash
}
