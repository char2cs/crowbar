package toolcheck

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

type Fact struct {
	Label string
	Value string
	Tone  view.Tone
	Note  string
}
