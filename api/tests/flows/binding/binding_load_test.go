package binding_test

import (
	"encoding/json"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		want    map[daemon.APIVersion]string
		wantErr error
	}{
		{
			name: "areas merge per version and one line switches a flow",
			files: map[string]string{
				"v0/thr.yaml": `thread.get: {method: GET, path: "/v0/threads/{id}"}` + "\n",
				"v0/spc.yaml": "space.list: {method: GET, path: /v0/projects}\n",
				"v1/thr.yaml": `thread.get: {method: GET, path: "/v1/threads/{id}"}` + "\n",
			},
			want: map[daemon.APIVersion]string{daemon.V0: "/v0/threads/t", daemon.V1: "/v1/threads/t"},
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

func TestShippedV0NamesTheAttachmentIDWireField(t *testing.T) {
	loaded, err := binding.Load(os.DirFS("."))
	require.NoError(t, err)
	repoScoped := map[string]any{"projectId": "p", "repoId": "r", "id": "chat", "attachmentId": "att", "fileName": "a.png"}
	homeScoped := map[string]any{"projectId": "p", "id": "chat", "attachmentId": "att", "fileName": "a.png"}
	actions := map[string]map[string]any{
		"thread.attachment.begin":       repoScoped,
		"thread.attachment.upload":      repoScoped,
		"home.thread.attachment.begin":  homeScoped,
		"home.thread.attachment.upload": homeScoped,
	}
	for action, args := range actions {
		t.Run(action, func(t *testing.T) {
			request, resolveErr := loaded.Resolve(daemon.V0, action, args)
			require.NoError(t, resolveErr)
			var body map[string]any
			require.NoError(t, json.Unmarshal(request.Body, &body))
			require.Equal(t, map[string]any{"id": "att", "fileName": "a.png"}, body)
			require.Contains(t, request.Path, "/chats/chat/")
		})
	}
}

func TestShippedV0BindsTheConsoleLogs(t *testing.T) {
	loaded, err := binding.Load(os.DirFS("."))
	require.NoError(t, err)
	request, err := loaded.Resolve(daemon.V0, "console.logs", nil)
	require.NoError(t, err)
	require.Equal(t, "/v0/console/logs", request.Path)
}

func TestShippedV1BindsTheExtensionAction(t *testing.T) {
	loaded, err := binding.Load(os.DirFS("."))
	require.NoError(t, err)
	request, err := loaded.Resolve(daemon.V1, "extension.action", map[string]any{"id": "git", "consent": "discard-work-at-risk"})
	require.NoError(t, err)
	require.Equal(t, "POST", request.Method)
	require.Equal(t, "/v1/ext/git/action", request.Path)
	require.JSONEq(t, `{"consent":"discard-work-at-risk"}`, string(request.Body))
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
	want map[daemon.APIVersion]string,
) {
	t.Helper()
	for version, path := range want {
		got, err := loaded.Resolve(version, "thread.get", map[string]any{"id": "t"})
		require.NoError(t, err)
		require.Equal(t, path, got.Path)
	}
}
