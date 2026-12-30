package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
)

type ServeFlows struct {
	Hosting hosting.Service
}

func NewServeFlows(
	p port.Set,
	c Core,
) ServeFlows {
	finder := locate.New(wirefolder.NewListing(p.FolderReader), c.Git)
	return ServeFlows{
		Hosting: hosting.New(hosting.Deps{Finder: finder, Exec: c.Exec()}),
	}
}
