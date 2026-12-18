package spy

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/install"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
)

type Rig struct {
	Installs install.Installs
	Power    power.Power
	Reads    contribution.Reader
}

func NewRig(
	life *FakeLife,
) Rig {
	installs, powers, reads := extension.New(life, life, life, FakeReads{})
	return Rig{Installs: installs, Power: powers, Reads: reads}
}
