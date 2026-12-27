package mark

import (
	"path"
	"strings"
)

type Board struct {
	changed *shelf
	ignored *shelf
}

func NewBoard(room int) *Board {
	return &Board{changed: newShelf(room), ignored: newShelf(room)}
}

func (b *Board) Add(entry Entry) {
	rel := path.Clean(entry.Path)
	own := Mark{Path: rel, Kind: entry.Kind, Conflicted: entry.Conflicted, reported: true}
	if entry.Kind == KindIgnored {
		b.ignored.put(own)
		return
	}
	b.changed.put(own)
	own.reported = false
	for end := strings.LastIndexByte(rel, '/'); end > 0; end = strings.LastIndexByte(rel[:end], '/') {
		own.Path = rel[:end]
		b.changed.put(own)
	}
}

func (b *Board) Marks() []Mark {
	return b.changed.marks
}

func (b *Board) Ignored() []Mark {
	return b.ignored.marks
}
