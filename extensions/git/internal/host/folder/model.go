package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/style"
)

type (
	Folder    = spec.Folder
	Spec      = spec.Spec
	State     = spec.State
	Phase     = spec.Phase
	Style     = style.Style
	Font      = style.Font
	TitleFrom = style.TitleFrom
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
