package launch

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type StopScope struct {
	Owner    extension.ID
	Template string
}
