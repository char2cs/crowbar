package mark

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/view"
)

const (
	rankNone = iota
	rankUntracked
	rankAdded
	rankRenamed
	rankModified
	rankConflicted
	rankDeleted
)

type mark struct {
	kind       Kind
	conflicted bool
}

func (m mark) rank() int {
	switch {
	case m.kind == KindUntracked:
		return rankUntracked
	case m.kind == KindAdded:
		return rankAdded
	case m.kind == KindRenamed:
		return rankRenamed
	case m.kind == KindModified && m.conflicted:
		return rankConflicted
	case m.kind == KindModified:
		return rankModified
	case m.kind == KindDeleted:
		return rankDeleted
	default:
		return rankNone
	}
}

func (m mark) tone() view.Tone {
	switch m.kind {
	case KindAdded, KindUntracked:
		return view.TonePositive
	case KindDeleted:
		return view.ToneNegative
	case KindRenamed:
		return view.ToneAccent
	case KindModified:
		return m.modifiedTone()
	case KindIgnored:
	}
	return view.ToneMuted
}

func (m mark) modifiedTone() view.Tone {
	if m.conflicted {
		return view.ToneNegative
	}
	return view.ToneWarning
}

func (m mark) Conflicted() bool {
	return m.conflicted
}

func (m mark) Badge() view.Badge {
	letter := string(m.kind)
	return view.Badge{Text: &letter, Tone: m.tone()}
}
