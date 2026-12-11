package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Contribution struct {
	Extension domain.ExtensionID
	Status    Status
	Footer    runtime.Footer
}
