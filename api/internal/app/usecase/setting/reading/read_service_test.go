package reading_test

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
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
	values  map[cell]domainsetting.Value
	getErr  error
	listErr error
}

func (f *fakeStore) ListByPrefix(
	_ context.Context,
	id domainextension.ID,
) (
	held []domainsetting.Value,
	err error,
) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	for _, value := range f.values {
		if value.Key.Prefix() == id.String() {
			held = append(held, value)
		}
	}
	slices.SortFunc(held, func(
		a domainsetting.Value,
		b domainsetting.Value,
	) int {
		return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.Space, b.Space))
	})
	return held, nil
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

func coreDeclarations() []settingdeclaration.Declaration {
	return []settingdeclaration.Declaration{
		{Key: coreFont, Kind: domainsetting.TypeNumber, Scope: domainsetting.ScopeGlobal, Fallback: fontDefault},
	}
}

type declared interface {
	reading.Installations
	reading.Declarations
}

func newReader(
	store *fakeStore,
	declarations declared,
) reading.Reader {
	return reading.New(store, declarations, declarations, coreDeclarations())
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

			value, err := newReader(&fakeStore{}, gitDeclarations()).Get(context.Background(), tc.key, tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.want, value.Raw)
		})
	}
}

func TestGetReturnsTheStoredValue(t *testing.T) {
	t.Parallel()
	store := &fakeStore{values: map[cell]domainsetting.Value{
		{key: gitTabWidth, space: spaceOne}: {Key: gitTabWidth, Space: spaceOne, Raw: "8"},
	}}

	value, err := newReader(store, gitDeclarations()).Get(context.Background(), gitTabWidth, spaceOne)

	require.NoError(t, err)
	assert.Equal(t, "8", value.Raw)
	assert.Equal(t, spaceOne, value.Space)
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

			_, err := newReader(&fakeStore{}, gitDeclarations()).Get(context.Background(), tc.key, "")

			assert.Equal(t, tc.want, problem.CodeOf(err))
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

			_, err := newReader(&fakeStore{}, gitDeclarations()).Get(context.Background(), tc.key, tc.space)

			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestListCoreReturnsEffectiveValues(t *testing.T) {
	t.Parallel()
	store := &fakeStore{values: map[cell]domainsetting.Value{{key: coreFont}: {Key: coreFont, Raw: "20"}}}

	core, err := newReader(store, gitDeclarations()).ListCore(context.Background(), "")

	require.NoError(t, err)
	assert.Equal(t, []domainsetting.Value{{Key: coreFont, Raw: "20"}}, core)
}

func TestListInstalledCarriesEachDeclarationWithItsValue(t *testing.T) {
	t.Parallel()
	declarations := gitDeclarations()
	store := &fakeStore{values: map[cell]domainsetting.Value{{key: gitCompact}: {Key: gitCompact, Raw: "true"}}}

	entries, err := newReader(store, declarations).ListInstalled(context.Background(), spaceOne)

	require.NoError(t, err)
	assert.Equal(t, []reading.ExtensionEntry{
		{Extension: gitID, Setting: declarations[gitID][0], Value: domainsetting.Value{Key: gitCompact, Raw: "true"}},
		{Extension: gitID, Setting: declarations[gitID][1], Value: domainsetting.Value{Key: gitTree, Raw: "true"}},
		{Extension: gitID, Setting: declarations[gitID][2], Value: domainsetting.Value{Key: gitTabWidth, Space: spaceOne, Raw: "4"}},
	}, entries)
}

func TestListInstalledRefusesAForeignKey(t *testing.T) {
	t.Parallel()
	declarations := fakeDeclarations{
		gitID: {{Key: "other.key", Type: "boolean", Default: false, Scope: "global"}},
	}

	_, err := newReader(&fakeStore{}, declarations).ListInstalled(context.Background(), "")

	require.Error(t, err)
}

func TestStoreFailuresAreWrapped(t *testing.T) {
	t.Parallel()

	_, err := newReader(&fakeStore{getErr: errStore}, gitDeclarations()).Get(context.Background(), gitCompact, "")

	require.ErrorIs(t, err, errStore)
}

func TestAResetMarkerReadsAsTheDeclaredDefault(t *testing.T) {
	t.Parallel()
	store := &fakeStore{values: map[cell]domainsetting.Value{
		{key: gitTree}: {Key: gitTree, Reset: true},
	}}

	value, err := newReader(store, gitDeclarations()).Get(context.Background(), gitTree, "")

	require.NoError(t, err)
	assert.Equal(t, domainsetting.Value{Key: gitTree, Raw: "true", Reset: true}, value)
}

func TestListInstalledWithoutASpaceNamesEveryStoredSpace(t *testing.T) {
	t.Parallel()
	declarations := gitDeclarations()
	store := &fakeStore{values: map[cell]domainsetting.Value{
		{key: gitTabWidth, space: spaceTwo}: {Key: gitTabWidth, Space: spaceTwo, Reset: true},
		{key: gitTabWidth, space: spaceOne}: {Key: gitTabWidth, Space: spaceOne, Raw: "8"},
		{key: gitTabWidth}:                  {Key: gitTabWidth, Raw: "2"},
	}}

	entries, err := newReader(store, declarations).ListInstalled(context.Background(), "")

	require.NoError(t, err)
	assert.Equal(t, []reading.ExtensionEntry{
		{Extension: gitID, Setting: declarations[gitID][0], Value: domainsetting.Value{Key: gitCompact, Raw: "false"}},
		{Extension: gitID, Setting: declarations[gitID][1], Value: domainsetting.Value{Key: gitTree, Raw: "true"}},
		{Extension: gitID, Setting: declarations[gitID][2], Value: domainsetting.Value{Key: gitTabWidth, Space: spaceOne, Raw: "8"}},
		{Extension: gitID, Setting: declarations[gitID][2], Value: domainsetting.Value{Key: gitTabWidth, Space: spaceTwo, Raw: "4", Reset: true}},
	}, entries)
}

func TestListWithoutASpaceWrapsAStoreFailure(t *testing.T) {
	t.Parallel()

	_, err := newReader(&fakeStore{listErr: errStore}, gitDeclarations()).ListInstalled(context.Background(), "")

	require.ErrorIs(t, err, errStore)
}
