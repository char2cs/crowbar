package conform

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type ServeArgver interface {
	APIDialed() bool

	APIServeArgv(templates model.TemplateCtx) ([]string, bool)
}
