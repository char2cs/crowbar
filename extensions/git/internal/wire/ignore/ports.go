package ignore

import (
	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	push "github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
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

func NewDeps(ports Ports) push.Deps {
	return push.Deps{
		Files:    file.NewFiles(ports.Files),
		Runner:   NewRunner(ports.Git),
		Patterns: NewPatterns(ports.Pusher),
		Badges:   badge.NewBadges(ports.Index, ports.Decorations),
	}
}
