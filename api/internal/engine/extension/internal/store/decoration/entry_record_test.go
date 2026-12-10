package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestEntryRecordKeepsItemsByteForByte(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "plain", data: `{"text":"M"}`},
		{name: "unicode", data: `{"text":"é ✓ 日本"}`},
		{name: "nested", data: `{"a":{"b":[1,2,{"c":null}]}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newGormRig(t)
			key := badge(gitOwner, "f1")
			g.set(t, key, tt.data)

			snapshot, err := g.store.Snapshot(context.Background(), spaceOne)

			require.NoError(t, err)
			require.Len(t, snapshot.Entries, 1)
			require.Equal(t, key, snapshot.Entries[0].Key)
			require.JSONEq(t, `[{"kind":"badge","data":`+tt.data+`}]`, string(snapshot.Entries[0].Items))
		})
	}
}

func TestEntryRecordKeysDifferBySurface(t *testing.T) {
	g := newGormRig(t)
	badges := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.badges")
	subtitle := keyOf(gitOwner, spaceOne, decoration.TargetFolder, "f1", "row.subtitle")
	g.set(t, badges, `{}`)
	require.NoError(t, g.store.Set(context.Background(), subtitle, itemsOf(decoration.KindSubtitle, `{}`)))

	require.ElementsMatch(t, []decoration.Key{badges, subtitle}, g.keys(t))
}
