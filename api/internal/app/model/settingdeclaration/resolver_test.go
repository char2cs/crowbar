package settingdeclaration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type fakeSource map[extension.ID][]registry.Setting

func (f fakeSource) Settings(
	id extension.ID,
) []registry.Setting {
	return f[id]
}

func newResolver() settingdeclaration.Resolver {
	return settingdeclaration.Resolver{
		Core: []settingdeclaration.Declaration{{Key: "shell.size", Fallback: "14"}},
		Source: fakeSource{
			"git": {{Key: "git.name", Type: "boolean", Scope: "global", Default: true}},
			"bad": {{Key: "other.name", Type: "boolean", Scope: "global", Default: true}},
		},
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		key  string
		want problem.Code
	}{
		{name: "core key", key: "shell.size"},
		{name: "extension key", key: "git.name"},
		{name: "undeclared key", key: "git.unknown", want: problem.NotFound},
		{name: "undeclared core key", key: "shell.unknown", want: problem.NotFound},
		{name: "key without a prefix", key: "bogus", want: problem.InvalidArgument},
		{name: "declaration the owner may not make", key: "bad.name", want: problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			decl, err := newResolver().Resolve(tc.key)

			if tc.want == "" {
				require.NoError(t, err)
				assert.Equal(t, tc.key, string(decl.Key))
				return
			}
			assert.Equal(t, tc.want, problem.CodeOf(err))
		})
	}
}

func TestExtensionListsTheOwnDeclarations(t *testing.T) {
	t.Parallel()

	decls, err := newResolver().Extension("git")

	require.NoError(t, err)
	require.Len(t, decls, 1)
	assert.Equal(t, "true", decls[0].Fallback)
}
