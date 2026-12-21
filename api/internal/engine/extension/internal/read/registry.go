package read

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Registry interface {
	Installed() []extension.ID
	Status(
		id extension.ID,
	) (
		status model.Status,
		err error,
	)
	On(
		id extension.ID,
	) bool
}
