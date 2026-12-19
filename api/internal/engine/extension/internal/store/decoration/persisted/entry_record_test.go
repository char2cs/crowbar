package persisted_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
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
			g := NewGormRig(t)
			key := Badge(GitOwner, "f1")
			g.Set(t, key, tt.data)

			snapshot, err := g.Store.Snapshot(context.Background(), SpaceOne)

			require.NoError(t, err)
			require.Len(t, snapshot.Entries, 1)
			require.Equal(t, key, snapshot.Entries[0].Key)
			require.JSONEq(t, `[{"kind":"badge","data":`+tt.data+`}]`, string(snapshot.Entries[0].Items))
		})
	}
}

func TestEntryRecordKeysDifferBySurface(t *testing.T) {
	g := NewGormRig(t)
	badges := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges")
	subtitle := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.subtitle")
	g.Set(t, badges, `{}`)
	require.NoError(t, g.Store.Set(context.Background(), subtitle, ItemsOf(facet.KindSubtitle, `{}`)))

	require.ElementsMatch(t, []subject.Key{badges, subtitle}, g.Keys(t))
}
