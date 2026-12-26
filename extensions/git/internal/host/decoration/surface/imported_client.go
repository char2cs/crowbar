package surface

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

type importedClient struct {
	imports Imports
}

func New(imports Imports) Client {
	return importedClient{imports: imports}
}

func (c importedClient) Get(
	target types.Target,
	surface string,
) []types.Decoration {
	return handover.Records(c.imports.Release, c.imports.Get(target, surface), copyDecoration)
}

func (c importedClient) Set(
	target types.Target,
	surface string,
	items []types.Decoration,
) error {
	return settle(c.imports.Release, c.imports.Set(target, surface, cm.ToList(items)))
}

func (c importedClient) Clear(
	target types.Target,
	surface string,
) error {
	return settle(c.imports.Release, c.imports.Clear(target, surface))
}

func settle(
	release handover.Release,
	settled outcome,
) error {
	if failure := settled.Err(); failure != nil {
		return host.Error(release, *failure)
	}
	return nil
}

func copyDecoration(
	release handover.Release,
	held types.Decoration,
) types.Decoration {
	if subtitle := held.Subtitle(); subtitle != nil {
		return types.DecorationSubtitle(types.Subtitle{Segments: copySegments(release, subtitle.Segments), Priority: subtitle.Priority})
	}
	if badge := held.Badge(); badge != nil {
		return types.DecorationBadge(copyBadge(release, *badge))
	}
	if chip := held.Chip(); chip != nil {
		return types.DecorationChip(copyChip(release, *chip))
	}
	if notice := held.Notice(); notice != nil {
		return types.DecorationNotice(copyNotice(release, *notice))
	}
	return types.DecorationActions(cm.ToList(handover.Records(release, *held.Actions(), copyAction)))
}

func copyBadge(
	release handover.Release,
	badge types.Badge,
) types.Badge {
	badge.Icon = copyOption(release, badge.Icon)
	badge.Text = copyOption(release, badge.Text)
	badge.Tooltip = copyOption(release, badge.Tooltip)
	return badge
}

func copyChip(
	release handover.Release,
	chip types.Chip,
) types.Chip {
	chip.Icon = copyOption(release, chip.Icon)
	chip.Segments = copySegments(release, chip.Segments)
	chip.Tooltip = copyOption(release, chip.Tooltip)
	chip.Action = copyOption(release, chip.Action)
	return chip
}

func copyNotice(
	release handover.Release,
	notice types.Notice,
) types.Notice {
	notice.Text = handover.Text(release, notice.Text)
	notice.Action = copyOption(release, notice.Action)
	notice.TurnID = copyOption(release, notice.TurnID)
	notice.Params = cm.ToList(handover.Records(release, notice.Params, handover.Pair))
	return notice
}

func copyAction(
	release handover.Release,
	action types.ActionState,
) types.ActionState {
	action.ID = handover.Text(release, action.ID)
	action.Label = copyOption(release, action.Label)
	action.Tooltip = copyOption(release, action.Tooltip)
	action.Params = cm.ToList(handover.Records(release, action.Params, handover.Pair))
	return action
}

func copySegments(
	release handover.Release,
	segments cm.List[types.Segment],
) cm.List[types.Segment] {
	return cm.ToList(handover.Records(release, segments, copySegment))
}

func copySegment(
	release handover.Release,
	segment types.Segment,
) types.Segment {
	segment.Text = handover.Text(release, segment.Text)
	return segment
}

func copyOption(
	release handover.Release,
	option cm.Option[string],
) cm.Option[string] {
	held := option.Some()
	if held == nil {
		return option
	}
	return cm.Some(handover.Text(release, *held))
}
