package fs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
)

func New(imports Imports) entry.Files {
	return port{imports: imports}
}
