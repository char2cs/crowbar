package merge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/join"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/move"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type mergeService struct {
	save.Committer
	join.Merger
	move.Reparenter
	audit.Probe
}
