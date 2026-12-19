package decoration

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Scope struct {
	Owner  extension.ID
	Space  string
	Target Target
}
