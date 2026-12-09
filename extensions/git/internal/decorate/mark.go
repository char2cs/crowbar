package decorate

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

func (m mark) tone() Tone {
	switch m.kind {
	case KindAdded, KindUntracked:
		return TonePositive
	case KindDeleted:
		return ToneNegative
	case KindRenamed:
		return ToneAccent
	case KindModified:
		return m.modifiedTone()
	default:
		return ToneMuted
	}
}

func (m mark) modifiedTone() Tone {
	if m.conflicted {
		return ToneNegative
	}
	return ToneWarning
}

func (m mark) badge() Badge {
	letter := string(m.kind)
	return Badge{Text: &letter, Tone: m.tone()}
}
