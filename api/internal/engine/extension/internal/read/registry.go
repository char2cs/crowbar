package read

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
)

type Registry interface {
	Installed() []extension.ID
	Status(
		id extension.ID,
	) (
		status health.Status,
		err error,
	)
	On(
		id extension.ID,
	) bool
	Health(
		id extension.ID,
	) domainhealth.Health
}
