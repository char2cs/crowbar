package schedule

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

const (
	eventFolderDeleted = "folder.deleted"
	eventThreadCreated = "thread.created"
	eventThreadOpened  = "thread.opened"
	eventThreadMoved   = "thread.moved"
	timerEventPrefix   = "timer:"
)

func (s *Service) Events() map[string]guest.EventFunc {
	return map[string]guest.EventFunc{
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
	call guest.Call,
	_ guest.Event,
) error {
	if !namesFolder(call) {
		return guest.Invalid("folder.deleted carries no space or folder")
	}
	return s.FolderDeleted(call.SpaceID, call.FolderID, call.FolderKey)
}

func (s *Service) onThread(handle func(string, string) error) guest.EventFunc {
	return func(
		call guest.Call,
		_ guest.Event,
	) error {
		if call.SpaceID == "" || call.ThreadID == "" {
			return guest.Invalid("thread event carries no space or thread")
		}
		return handle(call.SpaceID, call.ThreadID)
	}
}

func (s *Service) onTimer(id string) guest.EventFunc {
	return func(
		call guest.Call,
		_ guest.Event,
	) error {
		if call.SpaceID == "" {
			return guest.Invalid("timer carries no space")
		}
		return s.Timer(call.SpaceID, id)
	}
}

func namesFolder(call guest.Call) bool {
	named := call.SpaceID != "" && call.FolderID != ""
	return named && call.FolderKey != ""
}
