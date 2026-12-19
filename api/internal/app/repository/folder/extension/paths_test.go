package extension_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	extensionengine "github.com/char2cs/crowbar/api/internal/engine/extension"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

var (
	_ extensionfolder.PathAllocator = (*extension.Paths)(nil)
	_                               = extensionengine.FolderPorts{Allocations: (*extension.Paths)(nil)}
)

func TestExtensionPaths_AllocatePathIsIdempotentPerRetryKey(t *testing.T) {
	tests := []struct {
		name  string
		retry domainfolder.Key
		same  bool
	}{
		{"the same key replays the path", "call-1", true},
		{"another key allocates another", "call-2", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			paths := extension.NewPaths(fixture.Open(t))
			first, err := paths.AllocatePath(ctx, fixture.Extension, fixture.Space, "feat", "call-1")
			require.NoError(t, err)

			again, err := paths.AllocatePath(ctx, fixture.Extension, fixture.Space, "feat", tc.retry)

			require.NoError(t, err)
			assert.Equal(t, tc.same, first == again)
		})
	}
}

func TestExtensionPaths_Allocated(t *testing.T) {
	ctx := context.Background()
	paths := extension.NewPaths(fixture.Open(t))
	mine, err := paths.AllocatePath(ctx, fixture.Extension, fixture.Space, "feat", "call-1")
	require.NoError(t, err)
	tests := []struct {
		name  string
		owner domainextension.ID
		space string
		path  string
		want  bool
	}{
		{"the owner's allocation", fixture.Extension, fixture.Space, mine, true},
		{"another extension", "flow", fixture.Space, mine, false},
		{"another space", fixture.Extension, fixture.Other, mine, false},
		{"a path never allocated", fixture.Extension, fixture.Space, "/elsewhere", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := paths.Allocated(ctx, tc.owner, tc.space, tc.path)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestExtensionPaths_AllocatePathKeepsHintsDistinctOnDisk(t *testing.T) {
	type call struct {
		space string
		hint  string
		retry domainfolder.Key
	}
	tests := []struct {
		name   string
		first  call
		second call
	}{
		{"hints differing only by case", call{fixture.Space, "Feat", "call-1"}, call{fixture.Space, "feat", "call-2"}},
		{"the same hint in another space", call{fixture.Space, "feat", "call-1"}, call{fixture.Other, "feat", "call-2"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			paths := extension.NewPaths(fixture.Open(t))
			first, err := paths.AllocatePath(ctx, fixture.Extension, tc.first.space, tc.first.hint, tc.first.retry)
			require.NoError(t, err)

			second, err := paths.AllocatePath(ctx, fixture.Extension, tc.second.space, tc.second.hint, tc.second.retry)

			require.NoError(t, err)
			assert.False(t, strings.EqualFold(first, second))
		})
	}
}
