package timer

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule/internal/model"
)

type Registrar interface {
	Register(extension extension.ID, entries []model.Entry) error
	Unregister(extension extension.ID)
}
