package source

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
)

type Declarations interface {
	Lookup(
		id domain.ExtensionID,
	) (
		directory.Declaration,
		bool,
	)
}
