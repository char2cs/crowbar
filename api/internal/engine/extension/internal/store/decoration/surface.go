package decoration

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"

const (
	surfaceRowSubtitle    = "row.subtitle"
	surfaceRowBadges      = "row.badges"
	surfaceThreadChips    = "thread-header.chips"
	surfaceThreadNotices  = "thread.notices"
	surfaceRowActions     = "row.actions"
	surfaceSpaceActions   = "space.actions"
	surfaceComposerAction = "composer.actions"
)

func surfaceKind(
	surface string,
) (
	facet.Kind,
	bool,
) {
	switch surface {
	case surfaceRowSubtitle:
		return facet.KindSubtitle, true
	case surfaceRowBadges:
		return facet.KindBadge, true
	case surfaceThreadChips:
		return facet.KindChip, true
	case surfaceThreadNotices:
		return facet.KindNotice, true
	case surfaceRowActions, surfaceSpaceActions, surfaceComposerAction:
		return facet.KindActions, true
	}
	return "", false
}
