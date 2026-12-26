package decorationwire

import wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

type Chip struct {
	Icon     *string   `json:"icon,omitempty"`
	Segments []Segment `json:"segments"`
	Tooltip  *string   `json:"tooltip,omitempty"`
	Action   *string   `json:"action,omitempty"`
}

func FromChip(
	chip wittypes.Chip,
) (
	wired Chip,
	err error,
) {
	segments, err := segmentsOf(chip.Segments)
	if err != nil {
		return wired, err
	}
	return Chip{Icon: chip.Icon, Segments: segments, Tooltip: chip.Tooltip, Action: chip.Action}, nil
}

func (c Chip) Wit() (
	chip wittypes.Chip,
	err error,
) {
	segments, err := witSegments(c.Segments)
	if err != nil {
		return chip, err
	}
	return wittypes.Chip{Icon: c.Icon, Segments: segments, Tooltip: c.Tooltip, Action: c.Action}, nil
}
