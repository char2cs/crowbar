package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
)

type repeater struct {
	session *lifecycle.Session
}
