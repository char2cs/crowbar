package read

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Registry interface {
	Installed() []domain.ExtensionID
	Status(
		id domain.ExtensionID,
	) (
		status model.Status,
		err error,
	)
	On(
		id domain.ExtensionID,
	) bool
}
