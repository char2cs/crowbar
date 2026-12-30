package document_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/extension/document"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

type note struct {
	ID   string
	Tags []string
	Nest struct{ Version string }
}

type noteID string

func newNotes(
	t *testing.T,
) document.Store[note, noteID] {
	t.Helper()
	db, err := storesqlite.OpenDB(t.TempDir() + "/docs.db")
	require.NoError(t, err)
	docs, err := document.New(db, "notes", func(n note) noteID { return noteID(n.ID) })
	require.NoError(t, err)
	return docs
}

func TestDocuments_RoundTripsNestedValues(t *testing.T) {
	docs := newNotes(t)
	item := note{ID: "a", Tags: []string{"x", "y"}}
	item.Nest.Version = "1.0.0"

	require.NoError(t, docs.Save(t.Context(), item))
	item.Tags = []string{"z"}
	require.NoError(t, docs.Save(t.Context(), note{ID: "b"}))
	require.NoError(t, docs.Save(t.Context(), item))

	got, err := docs.FindByKey(t.Context(), "a")
	require.NoError(t, err)
	assert.Equal(t, &item, got)
	all, err := docs.FindAll(t.Context())
	require.NoError(t, err)
	assert.Len(t, all, 2)
}

func TestDocuments_MissingKeyIsNil(t *testing.T) {
	got, err := newNotes(t).FindByKey(t.Context(), "none")

	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestDocuments_DeleteRemoves(t *testing.T) {
	docs := newNotes(t)
	require.NoError(t, docs.Save(t.Context(), note{ID: "a"}))

	require.NoError(t, docs.Delete(t.Context(), "a"))

	got, err := docs.FindByKey(t.Context(), "a")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestDocuments_AtomicallyRollsBackOnError(t *testing.T) {
	docs := newNotes(t)
	boom := errors.New("boom")

	err := docs.Atomically(t.Context(), func(tx adapterstore.Tx[note, noteID]) error {
		require.NoError(t, tx.Save(t.Context(), note{ID: "a"}))
		return boom
	})

	require.ErrorIs(t, err, boom)
	got, err := docs.FindByKey(t.Context(), "a")
	require.NoError(t, err)
	assert.Nil(t, got)
}

type nestedCase struct {
	name  string
	outer error
	kept  int
}

func TestDocuments_AtomicallyWithinSharesTheFateOfTheOuterTransaction(t *testing.T) {
	tests := []nestedCase{
		{name: "both are kept", kept: 1},
		{name: "neither is kept", outer: errors.New("boom")},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt nestedCase) run(
	t *testing.T,
) {
	db, err := storesqlite.OpenDB(t.TempDir() + "/docs.db")
	require.NoError(t, err)
	switches := openNotes(t, db, "switches")
	books := openNotes(t, db, "books")

	err = switches.Atomically(t.Context(), func(tx adapterstore.Tx[note, noteID]) error {
		require.NoError(t, tx.Save(t.Context(), note{ID: "a"}))
		require.NoError(t, books.AtomicallyWithin(t.Context(), tx.Native(), saveNote(t)))
		return tt.outer
	})

	require.ErrorIs(t, err, tt.outer)
	assert.Len(t, allNotes(t, switches), tt.kept)
	assert.Len(t, allNotes(t, books), tt.kept)
}

func openNotes(
	t *testing.T,
	db *gorm.DB,
	table string,
) document.Store[note, noteID] {
	t.Helper()
	docs, err := document.New(db, table, func(n note) noteID { return noteID(n.ID) })
	require.NoError(t, err)
	return docs
}

func saveNote(
	t *testing.T,
) func(tx adapterstore.Tx[note, noteID]) error {
	t.Helper()
	return func(tx adapterstore.Tx[note, noteID]) error {
		return tx.Save(t.Context(), note{ID: "a"})
	}
}

func allNotes(
	t *testing.T,
	docs document.Store[note, noteID],
) []note {
	t.Helper()
	all, err := docs.FindAll(t.Context())
	require.NoError(t, err)
	return all
}

func TestDocuments_AtomicallyWithinRefusesAnotherKindOfTransaction(t *testing.T) {
	err := newNotes(t).AtomicallyWithin(t.Context(), "nothing", func(adapterstore.Tx[note, noteID]) error { return nil })

	require.ErrorContains(t, err, "not *gorm.DB")
}
