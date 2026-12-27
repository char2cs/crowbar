package mark

import (
	"strings"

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

type Mark struct {
	Path       string
	Kind       Kind
	Conflicted bool
	reported   bool
}

func (m Mark) order(other Mark) int {
	if m.Conflicted == other.Conflicted {
		return strings.Compare(m.Path, other.Path)
	}
	if m.Conflicted {
		return -1
	}
	return 1
}

func (m Mark) yieldsTo(held Mark) bool {
	if m.reported != held.reported {
		return held.reported
	}
	return m.rank() < held.rank()
}

func (m Mark) rank() int {
	switch {
	case m.Kind == KindUntracked:
		return rankUntracked
	case m.Kind == KindAdded:
		return rankAdded
	case m.Kind == KindRenamed:
		return rankRenamed
	case m.Kind == KindModified && m.Conflicted:
		return rankConflicted
	case m.Kind == KindModified:
		return rankModified
	case m.Kind == KindDeleted:
		return rankDeleted
	default:
		return rankNone
	}
}

func (m Mark) tone() view.Tone {
	switch m.Kind {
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

func (m Mark) modifiedTone() view.Tone {
	if m.Conflicted {
		return view.ToneNegative
	}
	return view.ToneWarning
}

func (m Mark) Badge() view.Badge {
	letter := string(m.Kind)
	return view.Badge{Text: &letter, Tone: m.tone()}
}
