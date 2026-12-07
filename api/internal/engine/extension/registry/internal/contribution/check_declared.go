package contribution

import (
	"slices"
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

func checkDeclared(set Set) error {
	err := checkNames(member(keyContrib, "decorations"), set.Decorations, decorationSubtitle, decorationBadges, decorationChips, decorationNotices)
	if err != nil {
		return err
	}
	if err = checkNames(member(keyContrib, "slots"), set.Slots, slotNewThreadFoot); err != nil {
		return err
	}
	return checkNames(member(keyContrib, "constraints"), set.Constraints, constraintMove, constraintFile)
}

func checkNames(
	key string,
	names []string,
	allowed ...string,
) error {
	for _, name := range names {
		if !slices.Contains(allowed, name) {
			return requireOneOf(key, name, allowed...)
		}
	}
	return rejectDuplicate(key, names)
}
