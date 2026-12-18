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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/decorationtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/facet"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

var errCommit = errors.New("commit failed")

func TestStoreAtomicity(t *testing.T) {
	store, backing := decorationtest.NewStore()
	backing.CommitErr = errCommit

	err := store.Set(
		context.Background(),
		decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"),
		decorationtest.ItemsOf(facet.KindBadge, `{"text":"M"}`),
	)

	require.ErrorIs(t, err, errCommit)
	require.Empty(t, backing.Entries)
	require.Zero(t, backing.Revisions[decorationtest.SpaceOne])
	require.Empty(t, backing.Signals)
}

func TestRevisionIncrementsOncePerChange(t *testing.T) {
	store, backing := decorationtest.NewStore()
	keyA := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges")
	keyB := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f2", "row.badges")

	require.NoError(t, store.Set(context.Background(), keyA, decorationtest.ItemsOf(facet.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), keyB, decorationtest.ItemsOf(facet.KindBadge, `{}`)))
	require.NoError(t, store.Clear(context.Background(), keyA))

	require.Equal(t, uint64(3), backing.Revisions[decorationtest.SpaceOne])
	require.Equal(t, uint64(2), backing.Entries[keyB].Revision)
	require.Equal(t, uint64(3), backing.Signals[2].Revision)
}

func TestStoreAdvance_SharesTheCounterWithChanges(t *testing.T) {
	store, backing := decorationtest.NewStore()
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, decorationtest.ItemsOf(facet.KindBadge, `{}`)))

	advanced, err := store.Advance(context.Background(), decorationtest.SpaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(2), advanced)
	require.Equal(t, uint64(2), backing.Revisions[decorationtest.SpaceOne])
}

func TestClear(t *testing.T) {
	store, backing := decorationtest.NewStore()
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, decorationtest.ItemsOf(facet.KindBadge, `{}`)))

	require.NoError(t, store.Clear(context.Background(), key))

	require.Empty(t, backing.Entries)
	require.Len(t, backing.Signals, 2)
	require.Equal(t, event.Signal{Name: event.DecorationsChanged, Target: decorationtest.SpaceOne, Revision: 2}, backing.Signals[1])
}

func TestClearMissingEntryIsNotAChange(t *testing.T) {
	store, backing := decorationtest.NewStore()

	err := store.Clear(context.Background(), decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"))

	require.NoError(t, err)
	require.Empty(t, backing.Signals)
	require.Zero(t, backing.Revisions[decorationtest.SpaceOne])
}

func TestClearRejectsInvalidKey(t *testing.T) {
	store, _ := decorationtest.NewStore()

	err := store.Clear(context.Background(), decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.unknown"))

	require.ErrorIs(t, err, fault.ErrInvalid)
}

func seed(
	t *testing.T,
	store *decoration.Store,
) {
	t.Helper()
	keys := []subject.Key{
		decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"),
		decorationtest.KeyOf(decorationtest.Other, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"),
		decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f2", "row.badges"),
		decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFile, "/a", "row.badges"),
		decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceTwo, subject.TargetFile, "/b", "row.badges"),
		decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceTwo, subject.TargetThread, "t1", "row.badges"),
	}
	for _, key := range keys {
		require.NoError(t, store.Set(context.Background(), key, decorationtest.ItemsOf(facet.KindBadge, `{}`)))
	}
}

func TestDeleteTarget(t *testing.T) {
	store, backing := decorationtest.NewStore()
	seed(t, store)
	before := len(backing.Signals)

	require.NoError(t, store.DeleteTarget(context.Background(), decorationtest.SpaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f1"}))

	require.Len(t, backing.Entries, 4)
	require.Len(t, backing.Signals, before+1)
	require.Equal(t, decorationtest.SpaceOne, backing.Signals[before].Target)
}

func TestDeleteTargetFileGone(t *testing.T) {
	store, backing := decorationtest.NewStore()
	seed(t, store)

	require.NoError(t, store.DeleteTarget(context.Background(), decorationtest.SpaceOne, subject.Target{Kind: subject.TargetFile, ID: "/a"}))

	require.NotContains(t, backing.Entries, decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFile, "/a", "row.badges"))
	require.Len(t, backing.Entries, 5)
}

func TestCloseSpaceDeletesOnlyItsFileEntries(t *testing.T) {
	store, backing := decorationtest.NewStore()
	seed(t, store)

	require.NoError(t, store.CloseSpace(context.Background(), decorationtest.SpaceOne))

	require.Len(t, backing.Entries, 5)
	require.Contains(t, backing.Entries, decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceTwo, subject.TargetFile, "/b", "row.badges"))
	require.NotContains(t, backing.Entries, decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFile, "/a", "row.badges"))
}

func TestDeleteExtensionIsOneChangePerSpace(t *testing.T) {
	store, backing := decorationtest.NewStore()
	seed(t, store)
	before := len(backing.Signals)

	require.NoError(t, store.DeleteExtension(context.Background(), decorationtest.GitOwner))

	require.Len(t, backing.Entries, 1)
	require.Contains(t, backing.Entries, decorationtest.KeyOf(decorationtest.Other, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"))
	require.Len(t, backing.Signals, before+2)
	require.Equal(t, decorationtest.SpaceOne, backing.Signals[before].Target)
	require.Equal(t, decorationtest.SpaceTwo, backing.Signals[before+1].Target)
}

func TestDeleteNothingIsNotAChange(t *testing.T) {
	store, backing := decorationtest.NewStore()

	require.NoError(t, store.DeleteExtension(context.Background(), decorationtest.GitOwner))

	require.Empty(t, backing.Signals)
}

func TestDeleteRejectsIncompleteInput(t *testing.T) {
	folder := subject.Target{Kind: subject.TargetFolder, ID: "f1"}
	tests := []struct {
		name string
		call func(*decoration.Store) error
	}{
		{"target empty space", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), "", folder)
		}},
		{"target zero", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), decorationtest.SpaceOne, subject.Target{})
		}},
		{"target empty kind", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), decorationtest.SpaceOne, subject.Target{ID: "f1"})
		}},
		{"target empty id", func(s *decoration.Store) error {
			return s.DeleteTarget(context.Background(), decorationtest.SpaceOne, subject.Target{Kind: subject.TargetFolder})
		}},
		{"close empty space", func(s *decoration.Store) error {
			return s.CloseSpace(context.Background(), "")
		}},
		{"extension empty owner", func(s *decoration.Store) error {
			return s.DeleteExtension(context.Background(), "")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := decorationtest.NewStore()
			seed(t, store)
			before := len(backing.Entries)

			var invalid fault.Invalid
			require.ErrorAs(t, tt.call(store), &invalid)
			require.Len(t, backing.Entries, before)
		})
	}
}

func TestGet(t *testing.T) {
	store, _ := decorationtest.NewStore()
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetThread, "t1", "thread.notices")
	items := decorationtest.ItemsOf(facet.KindNotice, `{"text":"x"}`)
	require.NoError(t, store.Set(context.Background(), key, items))

	tests := []struct {
		name string
		key  subject.Key
		want []facet.Item
	}{
		{"what it last pushed", key, items},
		{"nothing pushed", decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetThread, "t2", "thread.notices"), nil},
		{"another extension's items are not visible", decorationtest.KeyOf(decorationtest.Other, decorationtest.SpaceOne, subject.TargetThread, "t1", "thread.notices"), nil},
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
	store, backing := decorationtest.NewStore()
	seed(t, store)
	before := backing.Revisions[decorationtest.SpaceOne]

	require.NoError(t, store.DeleteExtension(context.Background(), decorationtest.GitOwner))

	require.Equal(t, before+1, backing.Revisions[decorationtest.SpaceOne])
	require.Equal(t, before+1, backing.Signals[len(backing.Signals)-2].Revision)
}

func TestSetStoresAndStamps(t *testing.T) {
	store, backing := decorationtest.NewStore()
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.subtitle")

	require.NoError(t, store.Set(context.Background(), key, decorationtest.ItemsOf(facet.KindSubtitle, `{"priority":0}`)))
	require.NoError(t, store.Set(context.Background(), key, decorationtest.ItemsOf(facet.KindSubtitle, `{"priority":1}`)))

	require.Equal(t, uint64(2), backing.Entries[key].Revision)
	require.Equal(t, []event.Signal{
		{Name: event.DecorationsChanged, Target: decorationtest.SpaceOne, Revision: 1},
		{Name: event.DecorationsChanged, Target: decorationtest.SpaceOne, Revision: 2},
	}, backing.Signals)
}

func TestSetSamePayloadIsNotAChange(t *testing.T) {
	store, backing := decorationtest.NewStore()
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetThread, "t1", "thread.notices")
	items := decorationtest.ItemsOf(facet.KindNotice, `{"text":"x"}`)

	require.NoError(t, store.Set(context.Background(), key, items))
	require.NoError(t, store.Set(context.Background(), key, items))

	require.Equal(t, uint64(1), backing.Revisions[decorationtest.SpaceOne])
	require.Len(t, backing.Signals, 1)
}

func TestSetRevisionIsPerSpace(t *testing.T) {
	store, backing := decorationtest.NewStore()

	require.NoError(t, store.Set(context.Background(), decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges"), decorationtest.ItemsOf(facet.KindBadge, `{}`)))
	require.NoError(t, store.Set(context.Background(), decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceTwo, subject.TargetFolder, "f2", "row.badges"), decorationtest.ItemsOf(facet.KindBadge, `{}`)))

	require.Equal(t, uint64(1), backing.Revisions[decorationtest.SpaceOne])
	require.Equal(t, uint64(1), backing.Revisions[decorationtest.SpaceTwo])
}

func TestSetEmptyItemsClears(t *testing.T) {
	store, backing := decorationtest.NewStore()
	key := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, subject.TargetFolder, "f1", "row.badges")
	require.NoError(t, store.Set(context.Background(), key, decorationtest.ItemsOf(facet.KindBadge, `{}`)))

	require.NoError(t, store.Set(context.Background(), key, nil))

	require.Empty(t, backing.Entries)
	require.Equal(t, uint64(2), backing.Revisions[decorationtest.SpaceOne])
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
			store, backing := decorationtest.NewStore()
			decorationtest.Fill(backing, tt.kind, tt.surface, tt.limit)

			overflow := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, tt.kind, "overflow", tt.surface)
			err := store.Set(context.Background(), overflow, decorationtest.ItemsOf(tt.item, `{}`))

			require.ErrorIs(t, err, ceiling.ErrFull)
			require.Len(t, backing.Entries, tt.limit)
			require.NotContains(t, backing.Entries, overflow)

			sibling := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, tt.other, "sibling", tt.surface)
			require.NoError(t, store.Set(context.Background(), sibling, decorationtest.ItemsOf(tt.item, `{}`)))

			existing := decorationtest.KeyOf(decorationtest.GitOwner, decorationtest.SpaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), existing, decorationtest.ItemsOf(tt.item, `{"text":"new"}`)))

			otherOwner := decorationtest.KeyOf(decorationtest.Other, decorationtest.SpaceOne, tt.kind, "t0", tt.surface)
			require.NoError(t, store.Set(context.Background(), otherOwner, decorationtest.ItemsOf(tt.item, `{}`)))
		})
	}
}

func TestSnapshotCarriesRevision(t *testing.T) {
	store, _ := decorationtest.NewStore()
	seed(t, store)

	snapshot, err := store.Snapshot(context.Background(), decorationtest.SpaceOne)

	require.NoError(t, err)
	require.Equal(t, uint64(4), snapshot.Revision)
	require.Len(t, snapshot.Entries, 4)
	for _, entry := range snapshot.Entries {
		require.Equal(t, decorationtest.SpaceOne, entry.Key.Space)
	}
	require.IsIncreasing(t, keysOf(snapshot.Entries))
}

func TestSnapshotOfEmptySpace(t *testing.T) {
	store, _ := decorationtest.NewStore()

	snapshot, err := store.Snapshot(context.Background(), decorationtest.SpaceOne)

	require.NoError(t, err)
	require.Zero(t, snapshot.Revision)
	require.Empty(t, snapshot.Entries)
}

func TestSnapshotRevisionAdvancesOnRemoval(t *testing.T) {
	store, _ := decorationtest.NewStore()
	seed(t, store)
	require.NoError(t, store.DeleteExtension(context.Background(), decorationtest.Other))

	snapshot, err := store.Snapshot(context.Background(), decorationtest.SpaceOne)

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
