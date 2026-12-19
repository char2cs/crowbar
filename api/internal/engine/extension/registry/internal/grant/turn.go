package grant

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Turn struct {
	Extension extension.ID
	Decision  Decision
	Providers []string
}
