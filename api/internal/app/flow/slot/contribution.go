package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type Contribution struct {
	Extension domain.ExtensionID
	Status    Status
	Footer    wit.Footer
}
