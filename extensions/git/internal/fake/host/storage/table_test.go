package storagefake_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

func TestTableOfServesSeededKeysThroughTheKVClient(t *testing.T) {
	cases := []struct {
		name     string
		keys     []string
		lookup   string
		wantFind bool
	}{
		{name: "seeded key is found", keys: []string{"a", "b"}, lookup: "a", wantFind: true},
		{name: "missing key is absent", keys: []string{"a"}, lookup: "z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, err := storagefake.Seeded(tc.keys...)
			expect.NoError(t, err)
			client := kv.Client{Imports: storagefake.TableOf(store)}
			entry, found, err := client.Get(tc.lookup)
			expect.NoError(t, err)
			expect.Equal(t, found, tc.wantFind)
			expect.Equal(t, slices.Equal(entry.Value, []byte(tc.lookup)), tc.wantFind)
		})
	}
}
