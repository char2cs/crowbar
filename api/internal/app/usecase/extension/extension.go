package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/install"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
)

func New(
	installer install.Installer,
	switcher power.Switcher,
	records install.Records,
	source contribution.Source,
) (
	installs install.Installs,
	powers power.Power,
	reads contribution.Reader,
) {
	return install.New(installer, records), power.New(switcher), contribution.New(source)
}
