package threadwire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadwire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestModelThreadSpec(t *testing.T) {
	prompt := "go"
	provider := "claude"
	tests := []struct {
		name  string
		wired wittypes.ThreadSpec
		want  threadview.ThreadSpec
	}{
		{
			name:  "optionals set",
			wired: wittypes.ThreadSpec{SpaceId: "space-1", Folder: "repo:/a", Prompt: &prompt, Provider: &provider},
			want:  threadview.ThreadSpec{SpaceID: "space-1", Folder: "repo:/a", Prompt: prompt, Provider: provider},
		},
		{
			name:  "optionals absent",
			wired: wittypes.ThreadSpec{SpaceId: "space-1", Folder: "repo:/a"},
			want:  threadview.ThreadSpec{SpaceID: "space-1", Folder: "repo:/a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, threadwire.ModelThreadSpec(tt.wired))
		})
	}
}
