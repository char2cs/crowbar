package ignore

import (
	hostdecoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
)

type Ports struct {
	Index       Index
	Pusher      Pusher
	Files       hostfs.Files
	Git         Git
	Decorations hostdecoration.Imports
}

func NewDeps(ports Ports) ignore.Deps {
	return ignore.Deps{
		Files:    NewFiles(ports.Files),
		Runner:   NewRunner(ports.Git),
		Patterns: NewPatterns(ports.Pusher),
		Badges:   NewBadges(ports.Index, ports.Decorations),
	}
}
