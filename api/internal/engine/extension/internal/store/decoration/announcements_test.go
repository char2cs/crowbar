package decoration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

func TestChangesAreSignalledOnlyAfterTheyCommit(t *testing.T) {
	tests := []struct {
		name string
		run  func(store decoration.Store) error
	}{
		{"set", func(store decoration.Store) error {
			return store.Set(context.Background(), keyOf(other, spaceOne, subject.TargetFolder, "f9", "row.badges"), itemsOf(subject.KindBadge, `{}`))
		}},
		{"clear", func(store decoration.Store) error {
			return store.Clear(context.Background(), keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges"))
		}},
		{"delete target", func(store decoration.Store) error {
			return store.DeleteTarget(context.Background(), spaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f1"})
		}},
		{"close space", func(store decoration.Store) error {
			return store.CloseSpace(context.Background(), spaceOne)
		}},
		{"delete extension", func(store decoration.Store) error {
			return store.DeleteExtension(context.Background(), gitOwner)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, backing := newStore()
			seed(t, store)
			entries := len(backing.entries)
			revisions := backing.revisions[spaceOne]
			signals := len(backing.signals)
			backing.commitErr = errCommit

			err := tt.run(store)

			require.ErrorIs(t, err, errCommit)
			require.Len(t, backing.entries, entries)
			require.Equal(t, revisions, backing.revisions[spaceOne])
			require.Len(t, backing.signals, signals)
		})
	}
}

func TestChangesAreSignalsNeverFacts(t *testing.T) {
	store, backing := newStore()
	seed(t, store)
	ctx := context.Background()
	key := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")

	require.NoError(t, store.Set(ctx, key, itemsOf(subject.KindBadge, `{"text":"X"}`)))
	require.NoError(t, store.Clear(ctx, key))
	require.NoError(t, store.DeleteTarget(ctx, spaceOne, subject.Target{Kind: subject.TargetFolder, ID: "f2"}))
	require.NoError(t, store.CloseSpace(ctx, spaceTwo))
	require.NoError(t, store.DeleteExtension(ctx, gitOwner))

	require.Zero(t, backing.emitted)
	require.NotEmpty(t, backing.signals)
	for _, sig := range backing.signals {
		require.Equal(t, event.DecorationsChanged, sig.Name)
	}
}

func TestAnnouncementsCarryWhatChanged(t *testing.T) {
	const keyJSON = `{"owner":"git","space":"space-1","target":{"kind":"folder","id":"f1"},"surface":"row.badges"}`
	const fileJSON = `{"owner":"git","space":"space-1","target":{"kind":"file","id":"/a"},"surface":"row.badges"}`
	folder := keyOf(gitOwner, spaceOne, subject.TargetFolder, "f1", "row.badges")
	muted := itemsOf(subject.KindBadge, `{"tone":1}`)[0]
	lettered := itemsOf(subject.KindBadge, `{"text":"M"}`)[0]
	tests := []announcementCase{
		{
			name: "set",
			run: func(store decoration.Store) error {
				return store.Set(context.Background(), folder, []stored.Item{lettered})
			},
			want: `{"changed":[{"key":` + keyJSON + `,"items":[{"kind":"badge","data":{"text":"M"}}]}],"removed":[]}`,
		},
		{
			name:   "clear",
			seeded: []subject.Key{folder},
			run: func(store decoration.Store) error {
				return store.Clear(context.Background(), folder)
			},
			want: `{"changed":[],"removed":[` + keyJSON + `]}`,
		},
		{
			name:   "scope removal",
			seeded: []subject.Key{folder},
			run: func(store decoration.Store) error {
				return store.DeleteExtension(context.Background(), gitOwner)
			},
			want: `{"changed":[],"removed":[` + fileJSON + `,` + keyJSON + `]}`,
		},
		{
			name:   "items dropped",
			seeded: []subject.Key{folder},
			run: func(store decoration.Store) error {
				return store.DeleteItems(context.Background(), gitOwner, func(
					key subject.Key,
					item stored.Item,
				) bool {
					return key.Target.Kind == subject.TargetFolder || string(item.Data) == string(muted.Data)
				})
			},
			want: `{"changed":[{"key":` + fileJSON + `,"items":[{"kind":"badge","data":{"text":"M"}}]}],"removed":[` + keyJSON + `]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type announcementCase struct {
	name   string
	seeded []subject.Key
	run    func(store decoration.Store) error
	want   string
}

func (c announcementCase) check(t *testing.T) {
	store, backing := newStore()
	file := keyOf(gitOwner, spaceOne, subject.TargetFile, "/a", "row.badges")
	muted := itemsOf(subject.KindBadge, `{"tone":1}`)[0]
	lettered := itemsOf(subject.KindBadge, `{"text":"M"}`)[0]
	require.NoError(t, store.Set(context.Background(), file, []stored.Item{muted, lettered}))
	for _, key := range c.seeded {
		require.NoError(t, store.Set(context.Background(), key, []stored.Item{lettered}))
	}
	before := len(backing.signals)

	require.NoError(t, c.run(store))

	require.Len(t, backing.signals, before+1)
	sent := backing.signals[before]
	require.Equal(t, spaceOne, sent.Target)
	require.Equal(t, c.want, string(sent.Payload))
}
