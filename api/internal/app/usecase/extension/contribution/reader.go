package contribution

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Reader interface {
	Contributions() model.ContributionsView
	Catalogue() registry.Catalogue
	SafeMode() model.SafeModeView
}
