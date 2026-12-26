package collection

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Contribution struct {
	Extension extension.ID
	Status    Status
	Footer    wittypes.Footer
}
