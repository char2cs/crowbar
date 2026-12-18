package side

import (
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/source"
)

type (
	Files           = source.Files
	Git             = source.Git
	InvalidError    = fault.InvalidError
	NotRegularError = fault.NotRegularError
	Texts           = source.Texts
	TooLargeError   = fault.TooLargeError
	Working         = source.Working
)
