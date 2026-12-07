package manifest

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

func validateDeclared(parsed Manifest) error {
	contributes := parsed.Contributes
	key := func(name string) string { return member(keyContrib, name) }
	err := validateNames(key("decorations"), contributes.Decorations, decorationSubtitle, decorationBadges, decorationChips, decorationNotices)
	if err != nil {
		return err
	}
	if err = validateNames(key("slots"), contributes.Slots, slotNewThreadFoot); err != nil {
		return err
	}
	if err = validateNames(key("constraints"), contributes.Constraints, constraintMove, constraintFile); err != nil {
		return err
	}
	return validateHandlers(key("handlers"), contributes.Handlers)
}

func validateNames(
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

func validateHandlers(
	key string,
	handlers []string,
) error {
	for _, handler := range handlers {
		if !isToken(handler) {
			return reject(key, reasonToken)
		}
	}
	return nil
}
