package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Contribution struct {
	Extension domain.ExtensionID
	Status    Status
	Footer    wittypes.Footer
}
