package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/errand"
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
	Pulls       pr.Records
	Git         remote.Git
	Decorations badge.Decorations
	Marked      badge.Marked
	Protector   Protector
	Storage     badge.Storage
	Errands     errand.Spreader
	Logger      Logger
}
