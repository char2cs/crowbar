package app

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	appspace "github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

func NewSpaceRoots(imports space.Imports) appspace.Roots {
	return appspace.Roots{Spaces: space.New(imports)}
}

func NewOwnedRoots(
	imports space.Imports,
	folders folder.Imports,
) appspace.OwnedRoots {
	return appspace.OwnedRoots{Space: NewSpaceRoots(imports), Folders: folder.New(folders)}
}

func PortNow(imports port.Imports) time.Time {
	return port.New(imports).Clock.Now()
}

func PortShortNames(imports port.Imports) (
	first string,
	second string,
) {
	names := port.New(imports).Names
	return names.Short(), names.Short()
}

func PortWarn(
	imports port.Imports,
	message string,
) {
	port.New(imports).Logger.Warn(message)
}

func CoreGit(
	imports port.Imports,
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return flow.NewCore(port.New(imports), &appsession.Session{}).Git.Run(dir, args...)
}
