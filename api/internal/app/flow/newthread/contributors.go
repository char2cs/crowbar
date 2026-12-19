package newthread

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Contributors struct {
	Owner    extension.ID
	OwnerKey string
	Declared []extension.ID
}
