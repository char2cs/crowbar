package binding_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		want    map[engine.APIVersion]string
		wantErr error
	}{
		{
			name: "areas merge per version and one line switches a flow",
			files: map[string]string{
				"v0/thr.yaml": `thread.get: {method: GET, path: "/v0/threads/{id}"}` + "\n",
				"v0/spc.yaml": "space.list: {method: GET, path: /v0/projects}\n",
				"v1/thr.yaml": `thread.get: {method: GET, path: "/v1/threads/{id}"}` + "\n",
			},
			want: map[engine.APIVersion]string{engine.V0: "/v0/threads/t", engine.V1: "/v1/threads/t"},
		},
		{
			name: "duplicate action in one version",
			files: map[string]string{
				"v0/a.yaml": "x.y: {method: GET, path: /a}\n",
				"v0/b.yaml": "x.y: {method: GET, path: /b}\n",
			},
			wantErr: binding.ErrDuplicateAction,
		},
		{
			name:    "incomplete route",
			files:   map[string]string{"v1/a.yaml": "x.y: {method: GET}\n"},
			wantErr: binding.ErrIncompleteRoute,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loaded, err := binding.Load(mapFS(tc.files))
			require.ErrorIs(t, err, tc.wantErr)
			requirePaths(t, loaded, tc.want)
		})
	}
}

func mapFS(
	files map[string]string,
) (
	fsys fstest.MapFS,
) {
	fsys = fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func requirePaths(
	t *testing.T,
	loaded *binding.Binding,
	want map[engine.APIVersion]string,
) {
	t.Helper()
	for version, path := range want {
		got, err := loaded.Resolve(version, "thread.get", map[string]any{"id": "t"})
		require.NoError(t, err)
		require.Equal(t, path, got.Path)
	}
}
