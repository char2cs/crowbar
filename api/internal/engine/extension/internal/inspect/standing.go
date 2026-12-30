package inspect

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Standing interface {
	Find(
		id extension.ID,
	) (
		entry registry.Entry,
		enabled bool,
	)
	Name(
		id extension.ID,
	) string
	Crashed(
		id extension.ID,
	) bool
}
