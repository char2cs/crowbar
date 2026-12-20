package memory

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type row struct {
	ID   string
	Body string
}

func rowKey(r row) string { return r.ID }

func TestStore(t *testing.T) {
	failure := errors.New("store down")
	tests := []struct {
		name    string
		failing error
		check   func(t *testing.T, store *Store[row])
	}{
		{name: "saved rows are found by key", check: func(
			t *testing.T,
			store *Store[row],
		) {
			t.Helper()
			require.NoError(t, store.Save(t.Context(), row{ID: "a", Body: "x"}))
			found, err := store.FindByKey(t.Context(), "a")
			require.NoError(t, err)
			require.Equal(t, &row{ID: "a", Body: "x"}, found)
		}},
		{name: "a missing key finds nothing", check: func(
			t *testing.T,
			store *Store[row],
		) {
			t.Helper()
			found, err := store.FindByKey(t.Context(), "none")
			require.NoError(t, err)
			require.Nil(t, found)
		}},
		{name: "delete removes the row", check: func(
			t *testing.T,
			store *Store[row],
		) {
			t.Helper()
			require.NoError(t, store.Save(t.Context(), row{ID: "a"}))
			require.NoError(t, store.Delete(t.Context(), "a"))
			all, err := store.FindAll(t.Context())
			require.NoError(t, err)
			require.Empty(t, all)
		}},
		{name: "find all returns every row", check: func(
			t *testing.T,
			store *Store[row],
		) {
			t.Helper()
			require.NoError(t, store.Save(t.Context(), row{ID: "a"}))
			require.NoError(t, store.Save(t.Context(), row{ID: "b"}))
			all, err := store.FindAll(t.Context())
			require.NoError(t, err)
			require.ElementsMatch(t, []row{{ID: "a"}, {ID: "b"}}, all)
		}},
		{name: "a failing store reports its error on every call", failing: failure, check: func(
			t *testing.T,
			store *Store[row],
		) {
			t.Helper()
			require.ErrorIs(t, store.Save(t.Context(), row{ID: "a"}), failure)
			require.ErrorIs(t, store.Delete(t.Context(), "a"), failure)
			_, findErr := store.FindByKey(t.Context(), "a")
			require.ErrorIs(t, findErr, failure)
			_, allErr := store.FindAll(t.Context())
			require.ErrorIs(t, allErr, failure)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewStore(rowKey)
			store.Failing = tt.failing
			tt.check(t, store)
		})
	}
}
