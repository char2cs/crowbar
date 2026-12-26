package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	eventFolderDeleted = "folder.deleted"
	eventThreadCreated = "thread.created"
	eventThreadOpened  = "thread.opened"
	eventThreadMoved   = "thread.moved"
	timerEventPrefix   = "timer:"
)

func (s *scheduleService) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		eventFolderDeleted:                 s.folderDeleted,
		eventThreadCreated:                 s.onThread(s.placement.ThreadCreated),
		eventThreadOpened:                  s.onThread(s.placement.ThreadOpened),
		eventThreadMoved:                   s.onThread(s.placement.ThreadMoved),
		timerEventPrefix + TimerForgePoll:  s.onTimer(TimerForgePoll),
		timerEventPrefix + TimerPRSweep:    s.onTimer(TimerPRSweep),
		timerEventPrefix + TimerOriginSync: s.onTimer(TimerOriginSync),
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

func (s *scheduleService) onTimer(id string) route.EventFunc {
	return func(
		call invocation.Call,
		_ invocation.Event,
	) error {
		if call.SpaceID == "" {
			return problem.Invalid("timer carries no space")
		}
		return s.Timer(call.SpaceID, id)
	}
}
