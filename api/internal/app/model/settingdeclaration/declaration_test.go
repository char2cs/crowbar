package settingdeclaration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestNewDeclaresTheFallback(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		kind     string
		scope    string
		fallback any
		want     string
		wantErr  bool
	}{
		{name: "number", kind: "number", scope: "global", fallback: 14, want: "14"},
		{name: "boolean", kind: "boolean", scope: "space", fallback: true, want: "true"},
		{name: "no fallback", kind: "string", scope: "global", fallback: nil, want: ""},
		{name: "unknown type", kind: "colour", scope: "global", fallback: "red", wantErr: true},
		{name: "unknown scope", kind: "number", scope: "workspace", fallback: 14, wantErr: true},
		{name: "fallback of the wrong type", kind: "number", scope: "global", fallback: "big", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			decl, err := settingdeclaration.New("shell.size", tc.kind, tc.scope, tc.fallback)

			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, decl.Fallback)
		})
	}
}

func TestFromRegistryRefusesWhatTheOwnerMayNotDeclare(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		setting registry.Setting
		ok      bool
	}{
		{name: "own key", setting: registry.Setting{Key: "git.name", Type: "boolean", Scope: "global", Default: true}, ok: true},
		{name: "key outside the extension prefix", setting: registry.Setting{Key: "other.name", Type: "boolean", Scope: "global", Default: true}},
		{name: "unknown type", setting: registry.Setting{Key: "git.name", Type: "colour", Scope: "global", Default: "red"}},
		{name: "unknown scope", setting: registry.Setting{Key: "git.name", Type: "boolean", Scope: "workspace", Default: true}},
		{name: "default of the wrong type", setting: registry.Setting{Key: "git.name", Type: "boolean", Scope: "global", Default: "yes"}},
		{name: "unparsable key", setting: registry.Setting{Key: "bogus", Type: "boolean", Scope: "global", Default: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			decl, err := settingdeclaration.FromRegistry("git", tc.setting)

			if tc.ok {
				require.NoError(t, err)
				assert.Equal(t, domainsetting.Key("git.name"), decl.Key)
				return
			}
			require.Error(t, err)
		})
	}
}

func TestFromRegistryForeignKeyIsInvalid(t *testing.T) {
	t.Parallel()

	_, err := settingdeclaration.FromRegistry("git", registry.Setting{Key: "other.name", Type: "boolean", Scope: "global", Default: true})

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}
