package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/refresh"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/repo"
)

type (
	Checker    = repo.Checker
	Refreshing = refresh.Refreshing
)
