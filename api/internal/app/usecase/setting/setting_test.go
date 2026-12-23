package setting_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	setting "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	coreFont = "shell.fontSize"
	gitID    = domainextension.ID("git")
)

type cell struct {
	key   domainsetting.Key
	space string
}

type fakeStore struct {
	values map[cell]domainsetting.Value
}

func (f *fakeStore) ListByPrefix(
	_ context.Context,
	_ domainextension.ID,
) (
	[]domainsetting.Value,
	error,
) {
	return nil, nil
}

func (f *fakeStore) Get(
	_ context.Context,
	key domainsetting.Key,
	space string,
) (
	*domainsetting.Value,
	error,
) {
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

func newStore() *fakeStore {
	return &fakeStore{values: map[cell]domainsetting.Value{}}
}

func gitDeclarations() fakeDeclarations {
	return fakeDeclarations{
		gitID: {{Key: "git.tabWidth", Type: "number", Default: 4.0, Scope: "space"}},
	}
}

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

			reader, writer, err := setting.New(newStore(), gitDeclarations(), gitDeclarations(), tc.definitions)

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

	reader, writer, err := setting.New(newStore(), gitDeclarations(), gitDeclarations(), definitions)

	require.NoError(t, err)
	assert.NotNil(t, reader)
	assert.NotNil(t, writer)
}

func TestNewWiresTheReaderAndTheWriterToOneStore(t *testing.T) {
	t.Parallel()
	definitions := []setting.Definition{
		{Key: coreFont, Type: domainsetting.TypeNumber, Scope: domainsetting.ScopeGlobal, Default: 14},
	}
	reader, writer, err := setting.New(newStore(), gitDeclarations(), gitDeclarations(), definitions)
	require.NoError(t, err)

	before, beforeErr := reader.Get(context.Background(), coreFont, "")
	setErr := writer.Set(context.Background(), coreFont, "", "20")
	after, afterErr := reader.Get(context.Background(), coreFont, "")

	require.NoError(t, beforeErr)
	require.NoError(t, setErr)
	require.NoError(t, afterErr)
	assert.Equal(t, "14", before.Raw)
	assert.Equal(t, "20", after.Raw)
}
