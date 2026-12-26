package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
)

type repeater struct {
	session run.Session
}
