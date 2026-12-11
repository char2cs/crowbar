package slot

import "github.com/char2cs/crowbar/api/internal/domain"

type planned struct {
	extension domain.ExtensionID
	call      Call
}
