package app

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	appspace "github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

func NewSpaceRoots(imports space.Imports) appspace.Roots {
	return appspace.NewRoots(space.New(imports))
}

func PortNow(imports host.Imports) time.Time {
	return port.New(imports).Clock.Now()
}

func PortShortNames(imports host.Imports) (
	first string,
	second string,
) {
	names := port.New(imports).Names
	return names.Short(), names.Short()
}

func PortWarn(
	imports host.Imports,
	message string,
) {
	port.New(imports).Logger.Warn(message)
}

func CoreGit(
	imports host.Imports,
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return flow.NewCore(port.New(imports), appsession.New()).Git.Run(dir, args...)
}
