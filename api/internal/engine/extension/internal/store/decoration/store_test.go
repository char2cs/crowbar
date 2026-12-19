package decoration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

var errCommit = errors.New("commit failed")

func TestStoreAtomicity(t *testing.T) {
	store, backing := NewStore()
	backing.CommitErr = errCommit

	err := store.Set(
		context.Background(),
		KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges"),
		ItemsOf(facet.KindBadge, `{"text":"M"}`),
	)

	require.ErrorIs(t, err, errCommit)
	require.Empty(t, backing.Entries)
	require.Zero(t, backing.Revisions[SpaceOne])
	require.Empty(t, backing.Signals)
}

func TestRevisionIncrementsOncePerChange(t *testing.T) {
	store, backing := NewStore()
	keyA := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges")
	keyB := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f2", "row.badges")

	require.NoError(t, store.Set(context.Background(), keyA, ItemsOf(facet.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), keyB, ItemsOf(facet.KindBadge, `{}`)))
	require.NoError(t, store.Clear(context.Background(), keyA))

	require.Equal(t, uint64(3), backing.Revisions[SpaceOne])
	require.Equal(t, uint64(2), backing.Entries[keyB].Revision)
	require.Equal(t, uint64(3), backing.Signals[2].Revision)
}

func TestStoreAdvance_SharesTheCounterWithChanges(t *testing.T) {
	store, backing := NewStore()
	key := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, ItemsOf(facet.KindBadge, `{}`)))

	advanced, err := store.Advance(context.Background(), SpaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(2), advanced)
	require.Equal(t, uint64(2), backing.Revisions[SpaceOne])
}

func TestClear(t *testing.T) {
	store, backing := NewStore()
	key := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, ItemsOf(facet.KindBadge, `{}`)))

	require.NoError(t, store.Clear(context.Background(), key))

	require.Empty(t, backing.Entries)
	require.Len(t, backing.Signals, 2)
	require.Equal(t, event.Signal{Name: event.DecorationsChanged, Target: SpaceOne, Revision: 2}, backing.Signals[1])
}

func TestClearMissingEntryIsNotAChange(t *testing.T) {
	store, backing := NewStore()

	err := store.Clear(context.Background(), KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges"))

	require.NoError(t, err)
	require.Empty(t, backing.Signals)
	require.Zero(t, backing.Revisions[SpaceOne])
}

func TestClearRejectsInvalidKey(t *testing.T) {
	store, _ := NewStore()

	err := store.Clear(context.Background(), KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.unknown"))

	require.ErrorIs(t, err, fault.ErrInvalid)
}

func seed(
	t *testing.T,
	store decoration.Store,
) {
	t.Helper()
	keys := []subject.Key{
		KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges"),
		KeyOf(Other, SpaceOne, subject.TargetFolder, "f1", "row.badges"),
		KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f2", "row.badges"),
		KeyOf(GitOwner, SpaceOne, subject.TargetFile, "/a", "row.badges"),
		KeyOf(GitOwner, SpaceTwo, subject.TargetFile, "/b", "row.badges"),
		KeyOf(GitOwner, SpaceTwo, subject.TargetThread, "t1", "row.badges"),
	}
	for _, key := range keys {
		require.NoError(t, store.Set(context.Background(), key, ItemsOf(facet.KindBadge, `{}`)))
	}
}

func TestDeleteTarget(t *testing.T) {
	store, backing := NewStore()
	seed(t, store)
	before := len(backing.Signals)

	require.NoError(t, store.DeleteTarget(context.Background(), SpaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f1"}))

	require.Len(t, backing.Entries, 4)
	require.Len(t, backing.Signals, before+1)
	require.Equal(t, SpaceOne, backing.Signals[before].Target)
}

func TestDeleteTargetFileGone(t *testing.T) {
	store, backing := NewStore()
	seed(t, store)

	require.NoError(t, store.DeleteTarget(context.Background(), SpaceOne, subject.Target{Kind: subject.TargetFile, ID: "/a"}))

	require.NotContains(t, backing.Entries, KeyOf(GitOwner, SpaceOne, subject.TargetFile, "/a", "row.badges"))
	require.Len(t, backing.Entries, 5)
}

func TestCloseSpaceDeletesOnlyItsFileEntries(t *testing.T) {
	store, backing := NewStore()
	seed(t, store)

	require.NoError(t, store.CloseSpace(context.Background(), SpaceOne))

	require.Len(t, backing.Entries, 5)
	require.Contains(t, backing.Entries, KeyOf(GitOwner, SpaceTwo, subject.TargetFile, "/b", "row.badges"))
	require.NotContains(t, backing.Entries, KeyOf(GitOwner, SpaceOne, subject.TargetFile, "/a", "row.badges"))
}

func TestDeleteExtensionIsOneChangePerSpace(t *testing.T) {
	store, backing := NewStore()
	seed(t, store)
	before := len(backing.Signals)

	require.NoError(t, store.DeleteExtension(context.Background(), GitOwner))

	require.Len(t, backing.Entries, 1)
	require.Contains(t, backing.Entries, KeyOf(Other, SpaceOne, subject.TargetFolder, "f1", "row.badges"))
	require.Len(t, backing.Signals, before+2)
	require.Equal(t, SpaceOne, backing.Signals[before].Target)
	require.Equal(t, SpaceTwo, backing.Signals[before+1].Target)
}

func TestDeleteNothingIsNotAChange(t *testing.T) {
	store, backing := NewStore()

	require.NoError(t, store.DeleteExtension(context.Background(), GitOwner))

	require.Empty(t, backing.Signals)
}

func TestDeleteRejectsIncompleteInput(t *testing.T) {
	folder := subject.Target{Kind: subject.TargetFolder, ID: "f1"}
	tests := []struct {
		name string
		call func(decoration.Store) error
	}{
		{"target empty space", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), "", folder)
		}},
		{"target zero", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), SpaceOne, subject.Target{})
		}},
		{"target empty kind", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), SpaceOne, subject.Target{ID: "f1"})
		}},
		{"target empty id", func(s decoration.Store) error {
			return s.DeleteTarget(context.Background(), SpaceOne, subject.Target{Kind: subject.TargetFolder})
		}},
		{"close empty space", func(s decoration.Store) error {
			return s.CloseSpace(context.Background(), "")
		}},
		{"extension empty owner", func(s decoration.Store) error {
			return s.DeleteExtension(context.Background(), "")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := NewStore()
			seed(t, store)
			before := len(backing.Entries)

			var invalid fault.Invalid
			require.ErrorAs(t, tt.call(store), &invalid)
			require.Len(t, backing.Entries, before)
		})
	}
}

func TestGet(t *testing.T) {
	store, _ := NewStore()
	key := KeyOf(GitOwner, SpaceOne, subject.TargetThread, "t1", "thread.notices")
	items := ItemsOf(facet.KindNotice, `{"text":"x"}`)
	require.NoError(t, store.Set(context.Background(), key, items))

	tests := []struct {
		name string
		key  subject.Key
		want []facet.Item
	}{
		{"what it last pushed", key, items},
		{"nothing pushed", KeyOf(GitOwner, SpaceOne, subject.TargetThread, "t2", "thread.notices"), nil},
		{"another extension's items are not visible", KeyOf(Other, SpaceOne, subject.TargetThread, "t1", "thread.notices"), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.Get(context.Background(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestRemovalIsOneRevisionPerSpace(t *testing.T) {
	store, backing := NewStore()
	seed(t, store)
	before := backing.Revisions[SpaceOne]

	require.NoError(t, store.DeleteExtension(context.Background(), GitOwner))

	require.Equal(t, before+1, backing.Revisions[SpaceOne])
	require.Equal(t, before+1, backing.Signals[len(backing.Signals)-2].Revision)
}

func TestSetStoresAndStamps(t *testing.T) {
	store, backing := NewStore()
	key := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.subtitle")

	require.NoError(t, store.Set(context.Background(), key, ItemsOf(facet.KindSubtitle, `{"priority":0}`)))
	require.NoError(t, store.Set(context.Background(), key, ItemsOf(facet.KindSubtitle, `{"priority":1}`)))

	require.Equal(t, uint64(2), backing.Entries[key].Revision)
	require.Equal(t, []event.Signal{
		{Name: event.DecorationsChanged, Target: SpaceOne, Revision: 1},
		{Name: event.DecorationsChanged, Target: SpaceOne, Revision: 2},
	}, backing.Signals)
}

func TestSetSamePayloadIsNotAChange(t *testing.T) {
	store, backing := NewStore()
	key := KeyOf(GitOwner, SpaceOne, subject.TargetThread, "t1", "thread.notices")
	items := ItemsOf(facet.KindNotice, `{"text":"x"}`)

	require.NoError(t, store.Set(context.Background(), key, items))
	require.NoError(t, store.Set(context.Background(), key, items))

	require.Equal(t, uint64(1), backing.Revisions[SpaceOne])
	require.Len(t, backing.Signals, 1)
}

func TestSetRevisionIsPerSpace(t *testing.T) {
	store, backing := NewStore()

	require.NoError(t, store.Set(context.Background(), KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges"), ItemsOf(facet.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), KeyOf(GitOwner, SpaceTwo, subject.TargetFolder, "f2", "row.badges"), ItemsOf(facet.KindBadge, `{}`)))

	require.Equal(t, uint64(1), backing.Revisions[SpaceOne])
	require.Equal(t, uint64(1), backing.Revisions[SpaceTwo])
}

func TestSetEmptyItemsClears(t *testing.T) {
	store, backing := NewStore()
	key := KeyOf(GitOwner, SpaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, ItemsOf(facet.KindBadge, `{}`)))

	require.NoError(t, store.Set(context.Background(), key, nil))

	require.Empty(t, backing.Entries)
	require.Equal(t, uint64(2), backing.Revisions[SpaceOne])
}

func TestSetCaps(t *testing.T) {
	tests := []struct {
		name    string
		kind    subject.TargetKind
		surface string
		item    facet.Kind
		limit   int
		other   subject.TargetKind
	}{
		{"folder and thread share a cap", subject.TargetFolder, "row.badges", facet.KindBadge, ceiling.MaxDecorationsPerKind, subject.TargetFile},
		{"file entries have their own cap", subject.TargetFile, "row.badges", facet.KindBadge, ceiling.MaxDecorationsPerFileKind, subject.TargetThread},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := NewStore()
			Fill(backing, tt.kind, tt.surface, tt.limit)

			overflow := KeyOf(GitOwner, SpaceOne, tt.kind, "overflow", tt.surface)
			err := store.Set(context.Background(), overflow, ItemsOf(tt.item, `{}`))

			require.ErrorIs(t, err, ceiling.ErrFull)
			require.Len(t, backing.Entries, tt.limit)
			require.NotContains(t, backing.Entries, overflow)

			sibling := KeyOf(GitOwner, SpaceOne, tt.other, "sibling", tt.surface)
			require.NoError(t, store.Set(context.Background(), sibling, ItemsOf(tt.item, `{}`)))

			existing := KeyOf(GitOwner, SpaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), existing, ItemsOf(tt.item, `{"text":"new"}`)))

			otherOwner := KeyOf(Other, SpaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), otherOwner, ItemsOf(tt.item, `{}`)))
		})
	}
}

func TestSnapshotCarriesRevision(t *testing.T) {
	store, _ := NewStore()
	seed(t, store)

	snapshot, err := store.Snapshot(context.Background(), SpaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(4), snapshot.Revision)
	require.Len(t, snapshot.Entries, 4)
	for _, entry := range snapshot.Entries {
		require.Equal(t, SpaceOne, entry.Key.Space)
	}
	require.IsIncreasing(t, keysOf(snapshot.Entries))
}

func TestSnapshotOfEmptySpace(t *testing.T) {
	store, _ := NewStore()

	snapshot, err := store.Snapshot(context.Background(), SpaceOne)

	require.NoError(t, err)
	require.Zero(t, snapshot.Revision)
	require.Empty(t, snapshot.Entries)
}

func TestSnapshotRevisionAdvancesOnRemoval(t *testing.T) {
	store, _ := NewStore()
	seed(t, store)
	require.NoError(t, store.DeleteExtension(context.Background(), Other))

	snapshot, err := store.Snapshot(context.Background(), SpaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(5), snapshot.Revision)
	require.Len(t, snapshot.Entries, 3)
}

func keysOf(
	entries []stored.Entry,
) (
	keys []string,
) {
	keys = make([]string, 0, len(entries))
	for _, entry := range entries {
		keys = append(keys, entry.Key.String())
	}
	return keys
}
