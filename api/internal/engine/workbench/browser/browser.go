package browser

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser/internal/hub"
)

func New() (
	bridge Bridge,
) {
	return hub.New(time.After)
}
