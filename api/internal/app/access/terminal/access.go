package terminal

import (
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/launcher"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/profile"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/reaper"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/roster"
	"github.com/char2cs/crowbar/api/internal/app/access/terminal/theme"
)

type Access struct {
	Launcher   launcher.Launcher
	Roster     roster.Roster
	Reaper     reaper.Reaper
	Attachment attachment.Attachment
	Theme      theme.Theme
	Profiles   profile.Profiles
	Editor     profile.Editor
}
