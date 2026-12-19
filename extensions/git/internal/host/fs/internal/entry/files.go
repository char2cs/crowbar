package entry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type Files interface {
	cli.Files
	Reader
}
