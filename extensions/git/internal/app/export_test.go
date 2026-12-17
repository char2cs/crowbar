package app

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type Session = session

func (s *Session) Enter(call guest.Call) {
	s.enter(call)
}

func NewRetryRoutes(
	provisionRetry guest.ActionFunc,
	integrateRetry guest.ActionFunc,
	discardRetry guest.ActionFunc,
) retryRoutes {
	return newRetryRoutes(provisionRetry, integrateRetry, discardRetry)
}

func UnionActions(
	kind string,
	parts ...map[string]guest.ActionFunc,
) (
	merged map[string]guest.ActionFunc,
	err error,
) {
	return union(kind, parts...)
}

func EnteringAction(
	handler guest.ActionFunc,
	calls *Session,
) guest.ActionFunc {
	return enteringAction(handler, calls.enter)
}

func EnteringTool(
	handler guest.ToolFunc,
	calls *Session,
) guest.ToolFunc {
	return enteringTool(handler, calls.enter)
}

func EnteringEvent(
	handler guest.EventFunc,
	calls *Session,
) guest.EventFunc {
	return enteringEvent(handler, calls.enter)
}

func EnteringSlot(
	handler guest.SlotFunc,
	calls *Session,
) guest.SlotFunc {
	return enteringSlot(handler, calls.enter)
}

func EnterThrough(
	calls *Session,
	routes map[string]guest.ActionFunc,
) map[string]guest.ActionFunc {
	return entering(calls, routes, enteringAction)
}

func NewSpaceRoots(imports space.Imports) spaceRoots {
	return spaceRoots{spaces: space.New(imports)}
}

func NewOwnedRoots(
	imports space.Imports,
	folders folder.Imports,
) ownedRoots {
	return ownedRoots{spaceRoots: NewSpaceRoots(imports), folders: folder.New(folders)}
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
