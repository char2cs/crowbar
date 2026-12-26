package terminal

import (
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
)

func New(
	stream attachment.SessionStream,
	creator launcher.SessionCreator,
	reader profile.Reader,
	writer profile.Writer,
	killer reaper.SessionKiller,
	index roster.SessionIndex,
	host theme.HostTheme,
	placement Placement,
) Access {
	return Access{
		Launcher:   launcher.New(creator, placement),
		Roster:     roster.New(index),
		Reaper:     reaper.New(killer),
		Attachment: attachment.New(stream),
		Theme:      theme.New(host),
		Profiles:   profile.NewProfiles(reader),
		Editor:     profile.NewEditor(writer),
	}
}
