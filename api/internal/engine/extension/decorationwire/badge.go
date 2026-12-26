package decorationwire

import wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

type Badge struct {
	Icon    *string `json:"icon,omitempty"`
	Text    *string `json:"text,omitempty"`
	Tone    string  `json:"tone"`
	Tooltip *string `json:"tooltip,omitempty"`
	Lead    bool    `json:"lead"`
	Compact bool    `json:"compact"`
}

func FromBadge(
	badge wittypes.Badge,
) (
	wired Badge,
	err error,
) {
	tone, err := toneName(badge.Tone)
	if err != nil {
		return wired, err
	}
	return Badge{
		Icon:    badge.Icon,
		Text:    badge.Text,
		Tone:    tone,
		Tooltip: badge.Tooltip,
		Lead:    badge.Lead,
		Compact: badge.Compact,
	}, nil
}

func (b Badge) Wit() (
	badge wittypes.Badge,
	err error,
) {
	tone, err := toneValue(b.Tone)
	if err != nil {
		return badge, err
	}
	return wittypes.Badge{
		Icon:    b.Icon,
		Text:    b.Text,
		Tone:    tone,
		Tooltip: b.Tooltip,
		Lead:    b.Lead,
		Compact: b.Compact,
	}, nil
}
