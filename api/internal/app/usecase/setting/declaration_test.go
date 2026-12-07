package setting_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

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
