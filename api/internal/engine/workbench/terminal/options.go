package terminal

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/persist"
)

type Options struct {
	Sessions persist.Store
	Home     string
	Clock    func() time.Time
	Ticks    <-chan time.Time
	Limits   Limits
}
