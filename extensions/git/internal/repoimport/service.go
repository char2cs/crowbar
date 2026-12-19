package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/swap"
)

type Service struct {
	adder   adopt.Adder
	renamer rename.Renamer
	changer swap.IconChanger
}

func New(deps setup.Deps) *Service {
	session := setup.NewSession(deps)
	creator := mint.New(session)
	locator := locate.New(session)
	return &Service{
		adder:   adopt.New(session, creator, stamp.New(session, creator), guard.New(session, creator)),
		renamer: rename.New(locator, creator),
		changer: swap.New(session, locator, creator),
	}
}
