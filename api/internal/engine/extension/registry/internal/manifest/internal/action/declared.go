package action

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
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

func CheckDeclared(parsed document.Manifest) error {
	contributes := parsed.Contributes
	key := func(name string) string { return refuse.Member(refuse.KeyContrib, name) }
	err := refuse.Names(key("decorations"), contributes.Decorations, decorationSubtitle, decorationBadges, decorationChips, decorationNotices)
	if err != nil {
		return err
	}
	if err = refuse.Names(key("slots"), contributes.Slots, slotNewThreadFoot); err != nil {
		return err
	}
	if err = refuse.Names(key("constraints"), contributes.Constraints, constraintMove, constraintFile); err != nil {
		return err
	}
	return validateHandlers(key("handlers"), contributes.Handlers)
}

func validateHandlers(
	key string,
	handlers []string,
) error {
	for _, handler := range handlers {
		if !charset.IsToken(handler) {
			return refuse.Reject(key, refuse.ReasonToken)
		}
	}
	return nil
}
