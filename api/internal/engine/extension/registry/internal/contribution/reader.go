package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
)

func NewReader(
	packages Package,
) *Reader {
	return read.NewReader(packages)
}
