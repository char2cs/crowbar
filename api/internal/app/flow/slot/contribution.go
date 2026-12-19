package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Contribution struct {
	Extension extension.ID
	Status    Status
	Footer    runtime.Footer
}
