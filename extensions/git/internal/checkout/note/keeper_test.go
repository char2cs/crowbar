package note_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

type remover struct {
	removed []string
	err     error
}

func (r *remover) ForceRemove(
	_ string,
	path string,
) error {
	r.removed = append(r.removed, path)
	return r.err
}

func seeded() note.Book {
	book := note.New(storage(fault.NewFaults()))
	for _, kept := range []note.Note{{Path: "/w/pr", Root: "/r", Detached: true}, {Path: "/w/row", Root: "/r"}, {Path: "/w/other", Root: "/q", Detached: true}} {
		if err := book.Put("s", kept); err != nil {
			return nil
		}
	}
	return book
}

func TestHeldAreTheDetachedCheckoutsOfARepository(t *testing.T) {
	held, err := note.NewKeeper(seeded(), &remover{}).Held("s", "/r")
	expect.Equal(t, err, nil)
	expect.Equal(t, held, []note.Note{{Path: "/w/pr", Root: "/r", Detached: true}})
}

func TestDropRemovesTheDirectoryThenTheNote(t *testing.T) {
	book, worktrees := seeded(), &remover{}
	expect.Equal(t, note.NewKeeper(book, worktrees).Drop("s", note.Note{Path: "/w/pr", Root: "/r"}), nil)
	expect.Equal(t, worktrees.removed, []string{"/w/pr"})
	_, held, err := book.Find("s", "/w/pr")
	expect.Equal(t, err, nil)
	expect.Equal(t, held, false)
}

func TestANoteStaysWhileItsDirectoryDoes(t *testing.T) {
	book, boom := seeded(), errors.New("boom")
	err := note.NewKeeper(book, &remover{err: boom}).Drop("s", note.Note{Path: "/w/pr"})
	expect.Equal(t, errors.Is(err, boom), true)
	_, held, err := book.Find("s", "/w/pr")
	expect.Equal(t, err, nil)
	expect.Equal(t, held, true)
}

type forgetCase struct {
	name string
	path string
}

func (tc forgetCase) run(t *testing.T) {
	book := seeded()
	expect.Equal(t, note.NewKeeper(book, &remover{}).Forget("s", tc.path), nil)
	_, held, err := book.Find("s", tc.path)
	expect.Equal(t, err, nil)
	expect.Equal(t, held, false)
}

func TestForgetDropsOnlyTheNote(t *testing.T) {
	for _, tc := range []forgetCase{{"noted", "/w/row"}, {"never noted", "/w/none"}} {
		t.Run(tc.name, tc.run)
	}
}
