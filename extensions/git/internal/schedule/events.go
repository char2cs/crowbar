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

func (s *Service) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		eventFolderDeleted:                 s.folderDeleted,
		eventThreadCreated:                 s.onThread(s.ThreadCreated),
		eventThreadOpened:                  s.onThread(s.ThreadOpened),
		eventThreadMoved:                   s.onThread(s.ThreadMoved),
		timerEventPrefix + TimerForgePoll:  s.onTimer(TimerForgePoll),
		timerEventPrefix + TimerPRSweep:    s.onTimer(TimerPRSweep),
		timerEventPrefix + TimerOriginSync: s.onTimer(TimerOriginSync),
	}
}

func (s *Service) folderDeleted(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" || call.FolderID == "" {
		return problem.Invalid("folder.deleted carries no space or folder")
	}
	if call.FolderKey == "" {
		return nil
	}
	return s.FolderDeleted(call.SpaceID, call.FolderID, call.FolderKey)
}

func (s *Service) onThread(handle func(string, string) error) route.EventFunc {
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

func (s *Service) onTimer(id string) route.EventFunc {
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
