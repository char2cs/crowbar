package entry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
)

type Files interface {
	file.Files
	Reader
}
