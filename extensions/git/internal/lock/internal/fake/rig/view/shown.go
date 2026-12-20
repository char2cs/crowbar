package view

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
)

type Shown interface {
	Badges() []decoration.Decoration
	ActionIDs() []string
}
