package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type findings struct {
	marks     *mark.Board
	ignored   []string
	untracked []string
}

func newFindings() *findings {
	return &findings{marks: mark.NewBoard(decorate.MostBadges)}
}

func (f *findings) take(entry porcelain.Entry) {
	f.marks.Add(mark.Entry{Path: entry.Path, Kind: mark.Kind(entry.Kind), Conflicted: entry.Conflicted})
	if !listing.MayHoldRules(entry.Path) {
		return
	}
	switch entry.Kind {
	case porcelain.KindIgnored:
		f.ignored = append(f.ignored, entry.Path)
	case porcelain.KindUntracked:
		f.untracked = append(f.untracked, entry.Path)
	case porcelain.KindModified, porcelain.KindAdded, porcelain.KindDeleted, porcelain.KindRenamed:
	}
}
