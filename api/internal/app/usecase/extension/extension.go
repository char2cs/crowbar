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
	catalogues contribution.Catalogues,
	clock power.Clock,
	reads installation.Reads,
) Usecase {
	return Usecase{
		Installs: installation.New(installer, records, clock, reads),
		Power:    power.New(switcher, clock),
		Reads:    contribution.New(source, catalogues),
	}
}
