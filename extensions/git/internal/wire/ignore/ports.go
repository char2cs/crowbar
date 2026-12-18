package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
)

type Ports struct {
	Index       Index
	Pusher      Pusher
	Files       entry.Files
	Git         Git
	Decorations surface.Imports
}

func NewDeps(ports Ports) ignore.Deps {
	return ignore.Deps{
		Files:    NewFiles(ports.Files),
		Runner:   NewRunner(ports.Git),
		Patterns: NewPatterns(ports.Pusher),
		Badges:   NewBadges(ports.Index, ports.Decorations),
	}
}
