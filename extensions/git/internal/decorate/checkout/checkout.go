package checkout

import (
	decoratemark "github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
)

type Checkout struct {
	Space   string
	Folder  string
	Path    string
	Place   Place
	Added   int
	Deleted int
	Pull    Pull
	Entries []decoratemark.Entry
}
