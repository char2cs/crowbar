package space_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

var errReach = errors.New("reach failed")

type reachFake struct {
	reached []string
	err     error
}

func (r reachFake) Covers(
	_ context.Context,
	_ extension.ID,
	_ string,
	path string,
) (
	bool,
	error,
) {
	return slices.Contains(r.reached, path), r.err
}

type rulesFake struct {
	constraint.Store
	candidates []string
	dropped    []string
}

func (r *rulesFake) DropFileWrite(
	_ context.Context,
	_ string,
	covered func(folder string) bool,
) error {
	for _, id := range r.candidates {
		if covered(id) {
			r.dropped = append(r.dropped, id)
		}
	}
	return nil
}

type badgesFake struct {
	decoration.Store
	files   []string
	data    string
	removed []string
}

func (b *badgesFake) DeleteItems(
	_ context.Context,
	owner extension.ID,
	drop func(key subject.Key, item stored.Item) bool,
) error {
	for _, file := range b.files {
		key := subject.Key{Owner: owner, Space: "one", Target: subject.Target{Kind: subject.TargetFile, ID: file}}
		if drop(key, stored.Item{Kind: subject.KindBadge, Data: json.RawMessage(b.data)}) {
			b.removed = append(b.removed, file)
		}
	}
	return nil
}

func encodedBadge(
	t *testing.T,
	badge wittypes.Badge,
) string {
	t.Helper()
	wired, err := decorationwire.FromBadge(badge)
	require.NoError(t, err)
	data, err := json.Marshal(wired)
	require.NoError(t, err)
	return string(data)
}

type pruneCase struct {
	name        string
	reach       reachFake
	spaces      spaces
	folders     folders
	data        string
	wantIgnored []ignoreCall
	wantRules   []string
	wantBadges  []string
	wantErr     bool
}

func TestPruner_Prune(t *testing.T) {
	muted := encodedBadge(t, wittypes.Badge{Tone: wittypes.ToneMuted})
	owned := []folder.Folder{
		{ID: "f1", OwnerKey: "a", Path: "/space/a"},
		{ID: "f2", OwnerKey: "b", Path: "/space/b"},
		{ID: "f3", OwnerKey: "c"},
	}
	tests := []pruneCase{
		{
			name:        "everything that no longer reaches is swept",
			reach:       reachFake{reached: []string{"/space/a"}},
			folders:     folders{held: owned},
			data:        muted,
			wantIgnored: []ignoreCall{{space: "one", key: "b"}, {space: "one", key: "c"}},
			wantRules:   []string{"f2", "f3"},
			wantBadges:  []string{"/space/b/x"},
		},
		{name: "a folder without a path is judged by the space root", reach: reachFake{reached: []string{"/space", "/space/a", "/space/b"}}, folders: folders{held: owned}, data: muted},
		{name: "a plain badge is never swept", folders: folders{held: owned}, data: encodedBadge(t, wittypes.Badge{Text: new("M"), Tone: wittypes.ToneMuted}), wantIgnored: []ignoreCall{{space: "one", key: "a"}, {space: "one", key: "b"}, {space: "one", key: "c"}}, wantRules: []string{"f1", "f2", "f3"}},
		{name: "a failing space listing sweeps nothing", spaces: spaces{err: errReach}, folders: folders{held: owned}, data: muted, wantErr: true},
		{name: "a failing folder listing sweeps nothing", folders: folders{err: errReach}, data: muted, wantErr: true},
		{name: "an unknown reach sweeps nothing", reach: reachFake{err: errReach}, folders: folders{held: owned[:2]}, data: muted, wantErr: true},
		{name: "an unreadable badge is reported", folders: folders{}, data: `{`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c pruneCase) check(t *testing.T) {
	if c.spaces.err == nil {
		c.spaces.held = []domainspace.Space{{ID: "one", Root: "/space"}}
	}
	ignore := &recordingIgnore{}
	rules := &rulesFake{candidates: []string{"f1", "f2", "f3"}}
	badges := &badgesFake{files: []string{"/space/a/x", "/space/b/x"}, data: c.data}
	pruner := space.NewPruner(c.spaces, c.folders, ignore, c.reach, rules, badges)

	err := pruner.Prune(t.Context(), "demo")

	require.Equal(t, c.wantErr, err != nil, err)
	require.Equal(t, c.wantIgnored, ignore.calls)
	require.Equal(t, c.wantRules, rules.dropped)
	require.Equal(t, c.wantBadges, badges.removed)
}
