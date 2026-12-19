package schedule

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type dueKey struct {
	extension extension.ID
	entry     string
	space     string
}
