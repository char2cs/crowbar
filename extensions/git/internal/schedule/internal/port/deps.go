package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

type Deps struct {
	Folders     row.Folders
	Threads     chat.Threads
	Forge       pr.Forge
	Git         remote.Git
	Chips       pr.Chips
	Decorations badge.Decorations
	Marked      badge.Marked
	Storage     badge.Storage
	Logger      Logger
}
