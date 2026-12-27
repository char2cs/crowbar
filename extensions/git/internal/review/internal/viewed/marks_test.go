package viewed_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/viewed"
)

const owner = "o1"

func everyMark(
	t *testing.T,
	marks viewed.Marks,
) (
	all map[string]string,
	pages int,
) {
	t.Helper()
	all = map[string]string{}
	from := new(string)
	for from != nil {
		page, err := marks.Page(owner, *from)
		requireNoError(t, err)
		for path, signature := range page.Marks {
			all[path] = signature
		}
		from = page.Next
		pages++
	}
	return all, pages
}

func TestMarksOfManyFilesAreReadInPages(t *testing.T) {
	records := newRecords()
	marks := viewed.New(records.store())
	for piece := range 20 {
		var sent []change.ViewedMark
		for at := range 5000 {
			sent = append(sent, change.ViewedMark{Path: fmt.Sprintf("src/internal/component-%02d/file-%05d.go", piece, at), Signature: "M||1|0"})
		}
		requireNoError(t, marks.Mark(owner, sent))
	}
	held, pages := everyMark(t, marks)
	requireEqual(t, len(held), 100_000)
	requireEqual(t, pages > 10, true)
	requireEqual(t, records.largest() < 1<<18, true)
}

func TestAMarkSurvivesAConcurrentWriter(t *testing.T) {
	records := newRecords()
	marks := viewed.New(records.store())
	requireNoError(t, marks.Mark(owner, []change.ViewedMark{{Path: "a.go", Signature: "1"}}))
	raced, err := codec.EncodeJSON(map[string]string{"a.go": "2", "kept.go": "9"})
	requireNoError(t, err)
	records.host.RaceWrite("review/o1/viewed/34", raced)
	requireNoError(t, marks.Mark(owner, []change.ViewedMark{{Path: "a.go", Signature: "3"}}))
	held, _ := everyMark(t, marks)
	requireEqual(t, held, map[string]string{"a.go": "3", "kept.go": "9"})
}

type records struct {
	host *fakestorage.Storage
	most int
}

func newRecords() *records {
	return &records{host: fake.NewHost("/viewed").Storage}
}

func (r *records) store() record.Store {
	return record.Store{Reader: r, Writer: r}
}

func (r *records) largest() int {
	return r.most
}

func (r *records) Get(key string) (
	entry record.Entry,
	found bool,
	err error,
) {
	stored, found, err := r.host.Get(key)
	return record.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (r *records) List(prefix string) (
	keys []string,
	err error,
) {
	return r.host.List(prefix)
}

func (r *records) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	r.most = max(r.most, len(value))
	if _, err := r.host.Set(key, value, &ifRevision); err != nil {
		return fault.ConflictError{}
	}
	return nil
}

func (r *records) Delete(
	key string,
	ifRevision uint64,
) error {
	return r.host.Delete(key, &ifRevision)
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
