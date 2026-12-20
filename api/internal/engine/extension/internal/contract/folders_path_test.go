package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersUpsertPathRule(t *testing.T) {
	outside := wittypes.ErrorInvalid{Value: "invalid: folder path lies outside the Space root and the allocated directories"}
	tests := []struct {
		name    string
		path    string
		arrange []func(*world)
		want    wittypes.Error
	}{
		{name: "inside the Space root", path: "/work/a"},
		{name: "the Space root itself", path: "/work"},
		{name: "inside an allocated directory", path: allocated + "/sub"},
		{name: "the allocated directory", path: allocated},
		{name: "outside both", path: "/etc/passwd", want: outside},
		{name: "a sibling sharing the root prefix", path: "/workshop", want: outside},
		{name: "dot dot out of the root", path: "/work/../etc", want: outside},
		{name: "relative", path: "work/a", want: wittypes.ErrorInvalid{Value: "invalid: folder path must be absolute"}},
		{
			name:    "a symlink inside the root pointing out",
			path:    "/work/link/x",
			arrange: []func(*world){withResolves(map[string]string{"/work/link": "/etc"})},
			want:    outside,
		},
		{
			name:    "a symlink pointing from outside into the root",
			path:    "/tmp/in/x",
			arrange: []func(*world){withResolves(map[string]string{"/tmp/in": "/work/deep"})},
		},
		{
			name:    "an unchanged path is not checked again",
			path:    "/etc/kept",
			arrange: []func(*world){withFolders(storedFolder(repoKey, "/etc/kept", folder.Ready(), ""))},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(tt.arrange...)

			result, err := w.api().Upsert(w.userCtx(t), readySpec(repoKey, tt.path), nil)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
		})
	}
}
