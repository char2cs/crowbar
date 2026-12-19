package continuation

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type wait struct {
	owner     extension.ID
	topic     string
	onTimeout []byte
	deadline  time.Time
	done      chan struct{}
	settled   bool
	result    outcome
}
