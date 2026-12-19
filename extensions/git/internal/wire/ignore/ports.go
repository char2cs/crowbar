package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/ignore/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/ignore/internal/file"
)

type Ports struct {
	Index       badge.Index
	Pusher      Pusher
	Files       entry.Files
	Git         Git
	Decorations surface.Imports
}

func NewDeps(ports Ports) ignore.Deps {
	return ignore.Deps{
		Files:    file.NewFiles(ports.Files),
		Runner:   NewRunner(ports.Git),
		Patterns: NewPatterns(ports.Pusher),
		Badges:   badge.NewBadges(ports.Index, ports.Decorations),
	}
}
