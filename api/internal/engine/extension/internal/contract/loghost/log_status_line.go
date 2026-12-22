package loghost

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type LogStatusLine struct {
	Tone wittypes.Tone
	Text string
}

func (l LogStatusLine) Named() notice.StatusLine {
	return notice.StatusLine{Tone: toneName(l.Tone), Text: l.Text}
}

func toneName(
	tone wittypes.Tone,
) string {
	switch tone {
	case wittypes.ToneNeutral:
	case wittypes.ToneMuted:
		return "muted"
	case wittypes.TonePositive:
		return "positive"
	case wittypes.ToneNegative:
		return "negative"
	case wittypes.ToneWarning:
		return "warning"
	case wittypes.ToneAccent:
		return "accent"
	}
	return "neutral"
}
