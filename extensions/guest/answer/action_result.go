package answer

import (
	"github.com/char2cs/crowbar/extensions/guest/follow"
)

type ActionResult struct {
	Value string
	Then  *follow.Up
}
