package ignore

import (
	hostdecoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/ignore/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/ignore/internal/file"
)

type Ports struct {
	Index       badge.Index
	Pusher      Pusher
	Files       hostfs.Files
	Git         Git
	Decorations hostdecoration.Imports
}

func NewDeps(ports Ports) ignore.Deps {
	return ignore.Deps{
		Files:    file.NewFiles(ports.Files),
		Runner:   NewRunner(ports.Git),
		Patterns: NewPatterns(ports.Pusher),
		Badges:   badge.NewBadges(ports.Index, ports.Decorations),
	}
}
