package queue

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Package struct {
	ID      extension.ID
	Version string
}
