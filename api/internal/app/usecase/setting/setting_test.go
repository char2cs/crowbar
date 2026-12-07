package setting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	setting "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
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
