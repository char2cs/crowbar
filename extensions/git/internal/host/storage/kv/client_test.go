package kv_test

import (
	"reflect"
	"slices"
	"testing"

	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestClientListsKeysByPrefixThroughTheImportTable(t *testing.T) {
	reader := storage.NewReviewReader(storagefake.TableOf(seeded(t, "review/a/2", "review/a/1", "review/b/1")))
	cases := []struct {
		name   string
		prefix string
		want   []string
	}{
		{"one owner", "review/a/", []string{"review/a/1", "review/a/2"}},
		{"everything", "review/", []string{"review/a/1", "review/a/2", "review/b/1"}},
		{"nothing", "locks/", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			keys, err := reader.List(tc.prefix)
			requireNoError(t, err)
			requireEqual(t, slices.Equal(keys, tc.want), true)
		})
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func seeded(
	t *testing.T,
	keys ...string,
) *domainstorage.Storage {
	t.Helper()
	store, err := storagefake.Seeded(keys...)
	requireNoError(t, err)
	return store
}
