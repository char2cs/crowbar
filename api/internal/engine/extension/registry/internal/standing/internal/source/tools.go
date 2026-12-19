package source

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type Tools interface {
	Tools(
		id string,
	) []tool.Definition
}
