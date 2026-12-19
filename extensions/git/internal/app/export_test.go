package app

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type Session = session

func (s *Session) Enter(call invocation.Call) {
	s.enter(call)
}

func NewRetryRoutes(
	provisionRetry route.ActionFunc,
	integrateRetry route.ActionFunc,
	discardRetry route.ActionFunc,
) retryRoutes {
	return newRetryRoutes(provisionRetry, integrateRetry, discardRetry)
}

func UnionActions(
	kind string,
	parts ...map[string]route.ActionFunc,
) (
	merged map[string]route.ActionFunc,
	err error,
) {
	return union(kind, parts...)
}

func EnteringAction(
	handler route.ActionFunc,
	calls *Session,
) route.ActionFunc {
	return enteringAction(handler, calls.enter)
}

func EnteringTool(
	handler route.ToolFunc,
	calls *Session,
) route.ToolFunc {
	return enteringTool(handler, calls.enter)
}

func EnteringEvent(
	handler route.EventFunc,
	calls *Session,
) route.EventFunc {
	return enteringEvent(handler, calls.enter)
}

func EnteringSlot(
	handler route.SlotFunc,
	calls *Session,
) route.SlotFunc {
	return enteringSlot(handler, calls.enter)
}

func EnterThrough(
	calls *Session,
	routes map[string]route.ActionFunc,
) map[string]route.ActionFunc {
	return entering(calls, routes, enteringAction)
}

func NewSpaceRoots(imports space.Imports) spaceRoots {
	return spaceRoots{spaces: space.New(imports)}
}

func NewOwnedRoots(
	imports space.Imports,
	folders folder.Imports,
) ownedRoots {
	return ownedRoots{spaceRoots: NewSpaceRoots(imports), folders: folderReaderOf(folders)}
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

func folderReaderOf(imports folder.Imports) folder.Reader {
	reader, _, _ := folder.New(imports)
	return reader
}
