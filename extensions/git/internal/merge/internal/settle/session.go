package settle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/shell"
)

type Session interface {
	shell.Runner
	shell.Probe
}
