package set

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

const (
	decorationSubtitle = "row.subtitle"
	decorationBadges   = "row.badges"
	decorationChips    = "thread-header.chips"
	decorationNotices  = "thread.notices"
	slotNewThreadFoot  = "new-thread.footer"
	constraintMove     = "move"
	constraintFile     = "file-write"
)

func checkDeclared(set Contributions) error {
	err := check.Names(check.Member(check.KeyContrib, "decorations"), set.Decorations, decorationSubtitle, decorationBadges, decorationChips, decorationNotices)
	if err != nil {
		return err
	}
	if err = check.Names(check.Member(check.KeyContrib, "slots"), set.Slots, slotNewThreadFoot); err != nil {
		return err
	}
	return check.Names(check.Member(check.KeyContrib, "constraints"), set.Constraints, constraintMove, constraintFile)
}
