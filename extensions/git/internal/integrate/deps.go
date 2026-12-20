package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retrystate"
)

const RetryKind = retrystate.Kind

type (
	Deps = lifecycle.Deps
)
