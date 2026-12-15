package app

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type Session = session

func (s *Session) Enter(call guest.Call) {
	s.enter(call)
}

var (
	NewRetryRoutes = newRetryRoutes
	UnionActions   = union[guest.ActionFunc]
	EnteringAction = enteringAction
	EnteringTool   = enteringTool
	EnteringEvent  = enteringEvent
	EnteringSlot   = enteringSlot
)

func EnterThrough(
	calls *Session,
	routes map[string]guest.ActionFunc,
) map[string]guest.ActionFunc {
	return entering(calls, routes, enteringAction)
}

func NewSpaceRoots(imports space.Imports) spaceRoots {
	return spaceRoots{spaces: space.New(imports)}
}

func PortNow(imports Imports) time.Time {
	return newPorts(imports).clock.Now()
}

func PortShortNames(imports Imports) (
	first string,
	second string,
) {
	names := newPorts(imports).names
	return names.Short(), names.Short()
}

func PortWarn(
	imports Imports,
	message string,
) {
	newPorts(imports).logger.Warn(message)
}

func CoreGit(
	imports Imports,
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return newCore(newPorts(imports), &session{}).git.Run(dir, args...)
}
