package owned

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Owner struct {
	ID      extension.ID
	Name    string
	Enabled bool
	Removes bool
}
