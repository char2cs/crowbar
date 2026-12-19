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
	adder   *adopt.Adder
	renamer *rename.Renamer
	changer *swap.IconChanger
}

func New(deps setup.Deps) *Service {
	creator := &mint.Creator{Session: setup.NewSession(deps)}
	protector := &guard.Protector{Marker: &stamp.Marker{Creator: creator}}
	locator := &locate.Locator{Creator: creator}
	return &Service{
		adder:   &adopt.Adder{Protector: protector},
		renamer: &rename.Renamer{Locator: locator},
		changer: &swap.IconChanger{Locator: locator},
	}
}
