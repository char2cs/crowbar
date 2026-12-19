package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type planned struct {
	extension extension.ID
	call      Call
}
