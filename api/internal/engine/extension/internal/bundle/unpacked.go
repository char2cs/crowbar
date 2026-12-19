package bundle

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Unpacked struct {
	ID      extension.ID
	Version string
	Digest  string
}
