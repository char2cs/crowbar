package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/style"
)

type (
	Folder = spec.Folder
)

const (
	PhaseReady  = spec.PhaseReady
	PhaseBusy   = spec.PhaseBusy
	PhaseFailed = spec.PhaseFailed

	FontHeading = style.FontHeading
	FontMono    = style.FontMono
	FontText    = style.FontText

	TitleFromThread = style.TitleFromThread
	TitleFromLabel  = style.TitleFromLabel
)
