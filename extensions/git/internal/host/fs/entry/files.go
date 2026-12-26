package entry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
)

type Files interface {
	port.Disk
	Reader
}
