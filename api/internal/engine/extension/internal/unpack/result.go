package unpack

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Result struct {
	ID      domain.ExtensionID
	Version string
	Digest  string
}
