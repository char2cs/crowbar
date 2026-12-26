package cleanup

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/port"
)

type folderCleaner struct {
	deps port.Deps
}

func New(deps port.Deps) Cleaner {
	return &folderCleaner{deps: deps}
}
