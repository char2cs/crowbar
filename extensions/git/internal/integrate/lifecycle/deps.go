package lifecycle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

type Deps struct {
	Folders    port.Folders
	Threads    port.Threads
	Operations port.Operations
	Merging    repo.Merging
	Restorer   repo.Restorer
	Strategies repo.Strategies
	Refresher  repo.Refresher
	Git        repo.Git
	Logger     port.Logger
}
