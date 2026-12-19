package kv_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/fixture/kvfix"
)

func TestClientListsKeysByPrefixThroughTheImportTable(t *testing.T) {
	reader := storage.NewReviewReader(kvfix.TableOf(kvfix.Seeded(t, "review/a/2", "review/a/1", "review/b/1")))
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
			kvfix.RequireNoError(t, err)
			kvfix.RequireEqual(t, slices.Equal(keys, tc.want), true)
		})
	}
}
