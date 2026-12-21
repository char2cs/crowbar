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
) Usecase {
	return Usecase{
		Installs: installation.New(installer, records),
		Power:    power.New(switcher),
		Reads:    contribution.New(source),
	}
}
