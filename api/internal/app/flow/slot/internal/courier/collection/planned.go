package collection

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Planned struct {
	Extension extension.ID
	Call      inquiry.Call
}
