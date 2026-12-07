package decoration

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
	Kind,
	bool,
) {
	switch surface {
	case surfaceRowSubtitle:
		return KindSubtitle, true
	case surfaceRowBadges:
		return KindBadge, true
	case surfaceThreadChips:
		return KindChip, true
	case surfaceThreadNotices:
		return KindNotice, true
	case surfaceRowActions, surfaceSpaceActions, surfaceComposerAction:
		return KindActions, true
	}
	return "", false
}
