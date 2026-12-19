package source

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
)

type Declarations interface {
	Lookup(
		id extension.ID,
	) (
		directory.Declaration,
		bool,
	)
}
