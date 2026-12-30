package note_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
)

func storage(faults *fault.Fake) kv.Client {
	return kv.New(fakestorage.Table(fakestorage.NewStorage(faults)))
}

func TestANoteIsKeptPerSpaceAndPath(t *testing.T) {
	book := note.New(storage(fault.NewFaults()))
	first := note.Note{Path: "/w/1", Root: "/r", Branch: "a", Commit: "c", Detached: true}
	expect.Equal(t, book.Put("s1", first), nil)
	expect.Equal(t, book.Put("s2", note.Note{Path: "/w/2"}), nil)
	listed, err := book.List("s1")
	expect.Equal(t, err, nil)
	expect.Equal(t, listed, []note.Note{first})
	found, held, err := book.Find("s1", "/w/1")
	expect.Equal(t, err, nil)
	expect.Equal(t, held, true)
	expect.Equal(t, found, first)
	expect.Equal(t, book.Delete("s1", "/w/1"), nil)
	_, held, err = book.Find("s1", "/w/1")
	expect.Equal(t, err, nil)
	expect.Equal(t, held, false)
}

type brokenCase struct {
	name string
	call fault.CallName
	use  func(book note.Book) error
}

func (tc brokenCase) run(t *testing.T) {
	faults := fault.NewFaults()
	book := note.New(storage(faults))
	expect.Equal(t, book.Put("s", note.Note{Path: "/w"}), nil)
	faults.Inject(tc.call, fault.NewError(fault.KindFailed, "boom"), 1)
	expect.Equal(t, tc.use(book) != nil, true)
}

func TestAStoreThatFailsIsReported(t *testing.T) {
	cases := []brokenCase{
		{"put", fault.CallStorageSet, func(book note.Book) error { return book.Put("s", note.Note{Path: "/x"}) }},
		{"find", fault.CallStorageGet, func(book note.Book) error {
			_, _, err := book.Find("s", "/w")
			return err
		}},
		{"list", fault.CallStorageList, func(book note.Book) error {
			_, err := book.List("s")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
