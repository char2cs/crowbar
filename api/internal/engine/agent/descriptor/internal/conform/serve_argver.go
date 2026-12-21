package conform

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type ServeArgver interface {
	APIDialed() bool

	APIServeArgv(templates template.Values) ([]string, bool)
}
