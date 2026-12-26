package serve

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type Argver interface {
	APIDialed() bool

	APIServeArgv(templates template.Values) ([]string, bool)
}
