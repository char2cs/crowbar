package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
)

func New(
	installer installation.Installer,
	switcher power.Switcher,
	records installation.Records,
	source contribution.Source,
) (
	installs installation.Installs,
	powers power.Power,
	reads contribution.Reader,
) {
	return installation.New(installer, records), power.New(switcher), contribution.New(source)
}
