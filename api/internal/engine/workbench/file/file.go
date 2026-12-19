package file

import (
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/exclude"
)

func DefaultExcludeNames() []string {
	return exclude.Names()
}
