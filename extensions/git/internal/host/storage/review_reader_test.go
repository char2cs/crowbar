package storage_test

import (
	"testing"

	storagefake "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestReviewStoresShareTheKeyValueTable(t *testing.T) {
	imports := storagefake.Table(seeded(t))
	requireNoError(t, storage.NewReviewWriter(imports).Set("review/a/1", []byte("one"), 0))
	reader := storage.NewReviewReader(imports)
	entry, found, err := reader.Get("review/a/1")
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireEqual(t, string(entry.Value), "one")
	keys, err := reader.List("review/")
	requireNoError(t, err)
	requireEqual(t, keys, []string{"review/a/1"})
}
