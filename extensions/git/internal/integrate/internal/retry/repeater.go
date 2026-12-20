package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type repeater struct {
	session *lifecycle.Session
}
