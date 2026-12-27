package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	eventFolderDeleted = "folder.deleted"
	eventThreadCreated = "thread.created"
	eventThreadOpened  = "thread.opened"
	eventThreadMoved   = "thread.moved"
	timerForgePoll     = "timer:forge-poll"
)

func (s *scheduleService) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		eventFolderDeleted: s.folderDeleted,
		eventThreadCreated: s.onThread(s.placement.ThreadPlaced),
		eventThreadMoved:   s.onThread(s.placement.ThreadPlaced),
		eventThreadOpened:  s.onThread(s.placement.ThreadOpened),
		timerForgePoll:     s.onThread(s.placement.ThreadOpened),
		errand.CatchUp:     s.onFolderOr(s.origin.CatchUp, s.onThread(s.origin.Follow)),
		errand.SweepPulls:  s.onFolderOr(s.pulls.Sweep, s.onSpace(s.pulls.SweepAll)),
	}
}

func (s *scheduleService) folderDeleted(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" || call.FolderID == "" {
		return problem.Invalid("folder.deleted carries no space or folder")
	}
	if call.FolderKey == "" {
		return nil
	}
	return s.cleaner.FolderDeleted(call.SpaceID, call.FolderID, call.FolderKey)
}

func (s *scheduleService) onThread(handle func(string, string) error) route.EventFunc {
	return func(
		call invocation.Call,
		_ invocation.Event,
	) error {
		if call.SpaceID == "" || call.ThreadID == "" {
			return problem.Invalid("thread event carries no space or thread")
		}
		return handle(call.SpaceID, call.ThreadID)
	}
}

func (s *scheduleService) onFolderOr(
	handle func(string, string) error,
	otherwise route.EventFunc,
) route.EventFunc {
	return func(
		call invocation.Call,
		event invocation.Event,
	) error {
		if call.SpaceID == "" || call.FolderKey == "" {
			return otherwise(call, event)
		}
		return handle(call.SpaceID, call.FolderKey)
	}
}

func (s *scheduleService) onSpace(handle func(string) error) route.EventFunc {
	return func(
		call invocation.Call,
		_ invocation.Event,
	) error {
		if call.SpaceID == "" {
			return problem.Invalid("event carries no space")
		}
		return handle(call.SpaceID)
	}
}
