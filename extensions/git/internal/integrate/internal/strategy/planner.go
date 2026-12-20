package strategy

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
)

type planner struct {
	session *lifecycle.Session
}
