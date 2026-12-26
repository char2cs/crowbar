package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/swap"
)

type importService struct {
	adder   adopt.Adder
	renamer rename.Runner
	changer swap.IconChanger
}
