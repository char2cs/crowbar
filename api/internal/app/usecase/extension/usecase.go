package extension

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/contribution"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
)

type Usecase struct {
	Installs installation.Installs
	Power    power.Power
	Reads    contribution.Reader
}
