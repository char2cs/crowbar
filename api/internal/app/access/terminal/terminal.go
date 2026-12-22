package terminal

import (
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
)

type engine interface {
	attachment.SessionStream
	launcher.SessionCreator
	profile.Reader
	profile.Writer
	reaper.SessionKiller
	roster.SessionIndex
	theme.HostTheme
}

func New(
	sessions engine,
	placement Placement,
) Access {
	return Access{
		Launcher:   launcher.New(sessions, placement),
		Roster:     roster.New(sessions),
		Reaper:     reaper.New(sessions),
		Attachment: attachment.New(sessions),
		Theme:      theme.New(sessions),
		Profiles:   profile.NewProfiles(sessions),
		Editor:     profile.NewEditor(sessions),
	}
}
