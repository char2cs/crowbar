package unpack

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Result struct {
	ID      extension.ID
	Version string
	Digest  string
}
