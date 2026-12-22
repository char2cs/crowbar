package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Deps struct {
	Folders     row.Folders
	Threads     chat.Threads
	Forge       pr.Forge
	Git         remote.Git
	Chips       pr.Chips
	Decorations badge.Decorations
	Marked      badge.Marked
	Protector   Protector
	Storage     badge.Storage
	Logger      Logger
}
