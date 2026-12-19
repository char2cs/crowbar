package fs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/entry"
)

func New(imports Imports) entry.Files {
	return port{imports: imports}
}
