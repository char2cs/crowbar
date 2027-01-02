package move

import (
	"cmp"
	"fmt"
	"slices"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	pending *Move
	failed  *Move
	left    []string
	owed    *Move
	fromDir string
	landed  *Move
}

func (b Book) Clone() Book {
	b.left = slices.Clone(b.left)
	return b
}

func (b *Book) Apply(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[Move](r)
	if err != nil {
		return
	}
	if body.Open() {
		b.pending = &body
		b.failed = nil
		return
	}
	if b.pending != nil && b.pending.RequestID == body.RequestID {
		b.pending = nil
	}
	if body.Phase == Failed {
		b.failed = &body
	}
	if body.Phase != Done {
		return
	}
	b.landed = &body
	b.left = slices.DeleteFunc(b.left, func(d string) bool { return d == body.ToDir })
	neverWorkedElsewhere := body.FromDir == ""
	stayedPut := body.FromDir == body.ToDir && body.Note == ""
	if neverWorkedElsewhere || stayedPut {
		return
	}
	leftBehind := body.FromDir != body.ToDir
	if leftBehind && !slices.Contains(b.left, body.FromDir) {
		b.left = append(b.left, body.FromDir)
	}
	if b.owed == nil {
		b.fromDir = body.FromDir
	}
	b.owed = &body
}

func (b *Book) NoteDelivered(requestID string) {
	if requestID != "" {
		b.owed = nil
	}
}

func (b Book) Pending() (
	Move,
	bool,
) {
	if b.pending == nil {
		return Move{}, false
	}
	return *b.pending, true
}

func (b Book) Failed() (
	Move,
	bool,
) {
	if b.failed == nil {
		return Move{}, false
	}
	return *b.failed, true
}

func (b Book) Left() []string { return slices.Clone(b.left) }

func (b Book) MovedTo() string {
	if b.landed == nil {
		return ""
	}
	return b.landed.ToDir
}

func (b Book) Latest() (
	Move,
	bool,
) {
	latest := cmp.Or(b.pending, b.landed)
	if latest == nil {
		return Move{}, false
	}
	return *latest, true
}

func (b Book) Note() string {
	m := b.owed
	if m == nil {
		return ""
	}
	note := ""
	if m.Note != "" {
		note = " " + m.Note
	}
	return fmt.Sprintf("<system-reminder>Crowbar moved this conversation to another folder. You now work in %s. "+
		"Run every command and write every file there. The folder you used before, %s, is no longer yours: "+
		"do not write to it. Uncommitted edits you made there were not brought over; do not re-apply them "+
		"unless the user asks.%s</system-reminder>\n\n", m.ToDir, b.fromDir, note)
}
