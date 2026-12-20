package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/join"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/save"
)

type mergeService struct {
	save.Committer
	join.Merger
	move.Reparenter
	audit.Probe
}
