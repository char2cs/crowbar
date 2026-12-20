package setting_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	setting "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/writing"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestNewRejectsInvalidCoreDeclarations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		definitions []setting.Definition
	}{
		{
			name: "key declared twice",
			definitions: []setting.Definition{
				{Key: coreFont, Type: "number", Scope: "global", Default: 14},
				{Key: coreFont, Type: "number", Scope: "global", Default: 15},
			},
		},
		{
			name: "default of the wrong type",
			definitions: []setting.Definition{
				{Key: coreFont, Type: "number", Scope: "global", Default: "big"},
			},
		},
		{
			name: "unknown type",
			definitions: []setting.Definition{
				{Key: coreFont, Type: "colour", Scope: "global", Default: "red"},
			},
		},
		{
			name: "unknown scope",
			definitions: []setting.Definition{
				{Key: coreFont, Type: "number", Scope: "workspace", Default: 14},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			reader, writer, err := setting.New(newStore(), gitDeclarations(), tc.definitions)

			require.Error(t, err)
			assert.Nil(t, reader)
			assert.Nil(t, writer)
		})
	}
}

func TestNewAcceptsCoreDeclarations(t *testing.T) {
	t.Parallel()

	definitions := []setting.Definition{
		{Key: domainsetting.Key(coreFont), Type: domainsetting.TypeNumber, Scope: domainsetting.ScopeGlobal, Default: 14},
		{Key: "shell.theme", Type: domainsetting.TypeString, Scope: domainsetting.ScopeGlobal, Default: "dark"},
	}

	reader, writer, err := setting.New(newStore(), gitDeclarations(), definitions)

	require.NoError(t, err)
	assert.NotNil(t, reader)
	assert.NotNil(t, writer)
}

func TestInvalidExtensionDeclarationsAreRefused(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		setting registry.Setting
	}{
		{
			name:    "key outside the extension prefix",
			setting: registry.Setting{Key: "other.name", Type: "boolean", Scope: "global", Default: true},
		},
		{
			name:    "unknown type",
			setting: registry.Setting{Key: "git.name", Type: "colour", Scope: "global", Default: "red"},
		},
		{
			name:    "unknown scope",
			setting: registry.Setting{Key: "git.name", Type: "boolean", Scope: "workspace", Default: true},
		},
		{
			name:    "default of the wrong type",
			setting: registry.Setting{Key: "git.name", Type: "boolean", Scope: "global", Default: "yes"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			declarations := fakeDeclarations{gitID: {tc.setting}}
			usecase := newUsecase(t, newStore(), declarations)

			_, err := usecase.Get(context.Background(), "git.name", "")

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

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
	values map[cell]domainsetting.Value
	getErr error
	setErr error
}

func (f *fakeStore) Get(
	_ context.Context,
	key domainsetting.Key,
	space string,
) (
	*domainsetting.Value,
	error,
) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	value, found := f.values[cell{key: key, space: space}]
	if !found {
		return nil, nil
	}
	return &value, nil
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

func coreDefinitions() []setting.Definition {
	return []setting.Definition{
		{Key: coreFont, Type: "number", Scope: "global", Default: 14},
	}
}

type handles struct {
	reading.Reader
	writing.Writer
}

func newUsecase(
	t *testing.T,
	store *fakeStore,
	declarations reading.Declarations,
) handles {
	t.Helper()
	reader, writer, err := setting.New(store, declarations, coreDefinitions())
	require.NoError(t, err)
	return handles{Reader: reader, Writer: writer}
}

func newStore() *fakeStore {
	return &fakeStore{values: map[cell]domainsetting.Value{}}
}

func TestGetReturnsDeclaredDefaultUntilSet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		key   string
		space string
		want  string
	}{
		{name: "core default", key: coreFont, want: fontDefault},
		{name: "extension boolean default", key: gitTree, want: "true"},
		{name: "space scoped default", key: gitTabWidth, space: spaceOne, want: "4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			usecase := newUsecase(t, newStore(), gitDeclarations())
			value, err := usecase.Get(context.Background(), tc.key, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.want, value.Raw)
		})
	}
}

func TestSetThenGetReturnsStoredValue(t *testing.T) {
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

			usecase := newUsecase(t, newStore(), gitDeclarations())
			ctx := context.Background()
			require.NoError(t, usecase.Set(ctx, tc.key, tc.space, tc.raw))

			value, err := usecase.Get(ctx, tc.key, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.raw, value.Raw)
			assert.Equal(t, tc.space, value.Space)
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
			usecase := newUsecase(t, store, gitDeclarations())

			err := usecase.Set(context.Background(), tc.key, tc.space, tc.raw)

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

			usecase := newUsecase(t, newStore(), gitDeclarations())
			ctx := context.Background()

			_, getErr := usecase.Get(ctx, tc.key, "")
			setErr := usecase.Set(ctx, tc.key, "", "x")

			assert.Equal(t, tc.want, problem.CodeOf(getErr))
			assert.Equal(t, tc.want, problem.CodeOf(setErr))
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

			usecase := newUsecase(t, newStore(), gitDeclarations())

			_, err := usecase.Get(context.Background(), tc.key, tc.space)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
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
		want  string
	}{
		{name: "global extension key", key: gitCompact, raw: "true", want: "false"},
		{name: "core key", key: coreFont, raw: "18", want: fontDefault},
		{name: "space scoped key", key: gitTabWidth, space: spaceOne, raw: "2", want: "4"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			usecase := newUsecase(t, newStore(), gitDeclarations())
			ctx := context.Background()
			require.NoError(t, usecase.Set(ctx, tc.key, tc.space, tc.raw))

			require.NoError(t, usecase.Reset(ctx, tc.key, tc.space))
			value, err := usecase.Get(ctx, tc.key, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.want, value.Raw)
		})
	}
}

func TestResetOfSpaceKeyLeavesOtherSpacesUnchanged(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(t, newStore(), gitDeclarations())
	ctx := context.Background()
	require.NoError(t, usecase.Set(ctx, gitTabWidth, spaceOne, "8"))
	require.NoError(t, usecase.Set(ctx, gitTabWidth, spaceTwo, "2"))

	require.NoError(t, usecase.Reset(ctx, gitTabWidth, spaceOne))

	other, err := usecase.Get(ctx, gitTabWidth, spaceTwo)
	require.NoError(t, err)
	assert.Equal(t, "2", other.Raw)
	reset, err := usecase.Get(ctx, gitTabWidth, spaceOne)
	require.NoError(t, err)
	assert.Equal(t, "4", reset.Raw)
}

func TestListCoreReturnsEffectiveValues(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(t, newStore(), gitDeclarations())
	ctx := context.Background()
	require.NoError(t, usecase.Set(ctx, coreFont, "", "20"))

	core, err := usecase.ListCore(ctx, "")

	require.NoError(t, err)
	assert.Equal(t, []domainsetting.Value{{Key: coreFont, Raw: "20"}}, core)
}

func TestListInstalledCarriesEachDeclarationWithItsValue(t *testing.T) {
	t.Parallel()

	declarations := gitDeclarations()
	usecase := newUsecase(t, newStore(), declarations)
	ctx := context.Background()
	require.NoError(t, usecase.Set(ctx, gitCompact, "", "true"))

	entries, err := usecase.ListInstalled(ctx, spaceOne)

	require.NoError(t, err)
	assert.Equal(t, []reading.ExtensionEntry{
		{Extension: gitID, Setting: declarations[gitID][0], Value: domainsetting.Value{Key: gitCompact, Raw: "true"}},
		{Extension: gitID, Setting: declarations[gitID][1], Value: domainsetting.Value{Key: gitTree, Raw: "true"}},
		{Extension: gitID, Setting: declarations[gitID][2], Value: domainsetting.Value{Key: gitTabWidth, Space: spaceOne, Raw: "4"}},
	}, entries)
}

func TestListInstalledRefusesAForeignKey(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(t, newStore(), fakeDeclarations{
		gitID: {{Key: "other.key", Type: "boolean", Default: false, Scope: "global"}},
	})

	_, err := usecase.ListInstalled(context.Background(), "")

	require.Error(t, err)
}

func TestStoreFailuresAreWrapped(t *testing.T) {
	t.Parallel()

	store := newStore()
	store.getErr = errStore
	usecase := newUsecase(t, store, gitDeclarations())

	_, err := usecase.Get(context.Background(), gitCompact, "")

	require.Error(t, err)
	assert.ErrorIs(t, err, errStore)
}
