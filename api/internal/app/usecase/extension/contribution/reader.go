package contribution

import (
	"github.com/char2cs/crowbar/api/internal/app/model/contributioncatalog"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Reader interface {
	Contributions() contributioncatalog.Catalog
	Catalogue() registry.Catalogue
	SafeMode() extensionview.SafeModeView
}
