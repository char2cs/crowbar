package writing_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const gitID domainextension.ID = "git"

const (
	coreFont    = "shell.fontSize"
	gitCompact  = "git.compactGitStatusBadges"
	gitTree     = "git.showGitStatusInFileTree"
	gitTabWidth = "git.tabWidth"
	spaceOne    = "space-1"
	spaceTwo    = "space-2"
	fontDefault = "14"
)

var errStore = errors.New("store unavailable")

type cell struct {
	key   domainsetting.Key
	space string
}

type fakeStore struct {
	values    map[cell]domainsetting.Value
	setErr    error
	listErr   error
	deleteErr error
}

func (f *fakeStore) ListByPrefix(
	_ context.Context,
	id domainextension.ID,
) (
	[]domainsetting.Value,
	error,
) {
	var held []domainsetting.Value
	for _, value := range f.values {
		if value.Key.OwnedBy(id) {
			held = append(held, value)
		}
	}
	return held, f.listErr
}

func (f *fakeStore) Set(
	_ context.Context,
	value domainsetting.Value,
) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.values[cell{key: value.Key, space: value.Space}] = value
	return nil
}

func (f *fakeStore) Delete(
	_ context.Context,
	key domainsetting.Key,
) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	for stored := range f.values {
		if stored.key == key {
			delete(f.values, stored)
		}
	}
	return nil
}

type fakeDeclarations map[domainextension.ID][]registry.Setting

func (f fakeDeclarations) Installed() []domainextension.ID {
	return slices.Sorted(maps.Keys(f))
}

func (f fakeDeclarations) Settings(
	id domainextension.ID,
) []registry.Setting {
	return f[id]
}

func gitDeclarations() fakeDeclarations {
	return fakeDeclarations{
		gitID: {
			{Key: gitCompact, Section: "Git View", Title: "Compact", Type: "boolean", Default: false, Scope: "global"},
			{Key: gitTree, Section: "File Tree", Title: "Show", Type: "boolean", Default: true, Scope: "global"},
			{Key: gitTabWidth, Section: "Git View", Title: "Tab", Type: "number", Default: 4.0, Scope: "space"},
		},
	}
}

func newWriter(
	store *fakeStore,
) writing.Writer {
	resolver := settingdeclaration.Resolver{
		Core: []settingdeclaration.Declaration{
			{Key: coreFont, Kind: domainsetting.TypeNumber, Scope: domainsetting.ScopeGlobal, Fallback: fontDefault},
		},
		Source: gitDeclarations(),
	}
	return writing.New(store, resolver)
}

func newStore() *fakeStore {
	return &fakeStore{values: map[cell]domainsetting.Value{}}
}

func TestSetStoresTheValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		key   string
		space string
		raw   string
	}{
		{name: "core number", key: coreFont, raw: "16"},
		{name: "extension boolean", key: gitCompact, raw: "true"},
		{name: "space scoped number", key: gitTabWidth, space: spaceOne, raw: "8"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			store := newStore()

			require.NoError(t, newWriter(store).Set(context.Background(), tc.key, tc.space, tc.raw))

			assert.Equal(t, domainsetting.Value{Key: domainsetting.Key(tc.key), Space: tc.space, Raw: tc.raw}, store.values[cell{key: domainsetting.Key(tc.key), space: tc.space}])
		})
	}
}

func TestSetRejectsValueOfWrongType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		key   string
		raw   string
		space string
	}{
		{name: "boolean from prose", key: gitCompact, raw: "maybe"},
		{name: "number from text", key: coreFont, raw: "big"},
		{name: "space number from text", key: gitTabWidth, raw: "wide", space: spaceOne},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := newStore()

			err := newWriter(store).Set(context.Background(), tc.key, tc.space, tc.raw)

			require.Error(t, err)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
			assert.Empty(t, store.values)
		})
	}
}

func TestUndeclaredKeysAreRefused(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		key  string
		want problem.Code
	}{
		{name: "undeclared extension key", key: "git.unknown", want: problem.NotFound},
		{name: "undeclared core key", key: "shell.unknown", want: problem.NotFound},
		{name: "key without a prefix", key: "bogus", want: problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			writer := newWriter(newStore())

			setErr := writer.Set(context.Background(), tc.key, "", "x")
			resetErr := writer.Reset(context.Background(), tc.key, "")

			assert.Equal(t, tc.want, problem.CodeOf(setErr))
			assert.Equal(t, tc.want, problem.CodeOf(resetErr))
		})
	}
}

func TestScopeMismatchIsInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		key   string
		space string
	}{
		{name: "global key given a Space", key: coreFont, space: spaceOne},
		{name: "space key without a Space", key: gitTabWidth, space: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			writer := newWriter(newStore())

			setErr := writer.Set(context.Background(), tc.key, tc.space, "1")
			resetErr := writer.Reset(context.Background(), tc.key, tc.space)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(setErr))
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(resetErr))
		})
	}
}

func TestResetRestoresDeclaredDefault(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		key   string
		space string
		raw   string
		want  map[cell]domainsetting.Value
	}{
		{name: "global extension key", key: gitCompact, raw: "true", want: map[cell]domainsetting.Value{}},
		{name: "core key", key: coreFont, raw: "18", want: map[cell]domainsetting.Value{}},
		{
			name: "space scoped key", key: gitTabWidth, space: spaceOne, raw: "2",
			want: map[cell]domainsetting.Value{{key: gitTabWidth, space: spaceOne}: {Key: gitTabWidth, Space: spaceOne, Raw: "4"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			store := newStore()
			writer := newWriter(store)
			ctx := context.Background()
			require.NoError(t, writer.Set(ctx, tc.key, tc.space, tc.raw))

			require.NoError(t, writer.Reset(ctx, tc.key, tc.space))

			assert.Equal(t, tc.want, store.values)
		})
	}
}

func TestResetOfSpaceKeyLeavesOtherSpacesUnchanged(t *testing.T) {
	t.Parallel()
	store := newStore()
	writer := newWriter(store)
	ctx := context.Background()
	require.NoError(t, writer.Set(ctx, gitTabWidth, spaceOne, "8"))
	require.NoError(t, writer.Set(ctx, gitTabWidth, spaceTwo, "2"))

	require.NoError(t, writer.Reset(ctx, gitTabWidth, spaceOne))

	assert.Equal(t, "2", store.values[cell{key: gitTabWidth, space: spaceTwo}].Raw)
	assert.Equal(t, "4", store.values[cell{key: gitTabWidth, space: spaceOne}].Raw)
}

func TestStoreFailuresAreWrapped(t *testing.T) {
	t.Parallel()
	store := newStore()
	store.setErr = errStore

	err := newWriter(store).Set(context.Background(), gitCompact, "", "true")

	require.ErrorIs(t, err, errStore)
}
