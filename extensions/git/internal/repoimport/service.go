package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/swap"
)

type Service struct {
	*adopt.Adder
	*rename.Renamer
	*swap.IconChanger
}

func New(deps setup.Deps) *Service {
	creator := &mint.Creator{Session: setup.NewSession(deps)}
	protector := &guard.Protector{Marker: &stamp.Marker{Creator: creator}}
	locator := &locate.Locator{Creator: creator}
	return &Service{
		Adder:       &adopt.Adder{Protector: protector},
		Renamer:     &rename.Renamer{Locator: locator},
		IconChanger: &swap.IconChanger{Locator: locator},
	}
}
