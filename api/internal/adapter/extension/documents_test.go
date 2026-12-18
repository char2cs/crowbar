package extension_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/extension"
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
) *extension.Documents[note, noteID] {
	t.Helper()
	db, err := storesqlite.OpenDB(t.TempDir() + "/docs.db")
	require.NoError(t, err)
	docs, err := extension.NewDocuments(db, "notes", func(n note) noteID { return noteID(n.ID) })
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
