package storm_test

import (
	"context"
	"maps"
	"net/http"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

type answeringEngine struct {
	answers map[string]string
	called  []string
}

func (e *answeringEngine) Resolve(
	_ daemon.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: http.MethodPost, Path: "/" + action}, nil
}

func (e *answeringEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	e.called = append(e.called, request.Path)
	if body, ok := e.answers[request.Path]; ok {
		return client.Response{Status: http.StatusOK, Body: []byte(body)}, nil
	}
	return client.Response{Status: http.StatusOK, Body: []byte(`{"data":{}}`)}, nil
}

func provisioned() *answeringEngine {
	return &answeringEngine{answers: map[string]string{
		"/home.folder.create":   `{"data":{"id":"folder-1"}}`,
		"/home.terminal.create": `{"data":{"sessionId":"session-1"}}`,
		"/pair.code":            `{"data":{"code":"123456"}}`,
		"/pair.redeem":          `{"data":{"clientId":"client-1"}}`,
		"/space.create":         `{"data":{"id":"space-2"}}`,
		"/home.thread.get":      `{"data":{"working":false,"title":"count to ten","terminalWait":{"kind":"workspace_trust","answers":[{"id":"answer-1"}]}}}`,
		"/thread.row.list":      `{"data":{"rows":[{"kind":"ask","body":{"askId":"ask-1","answerable":true}},{"kind":"shell","body":{"shellId":"dev-server","phase":"start"}}]}}`,
	}}
}

func requireWorldFields(
	t *testing.T,
	world storm.World,
	want map[string]string,
) {
	t.Helper()
	fields := reflect.ValueOf(world)
	for name, value := range want {
		require.Equal(t, value, fields.FieldByName(name).String(), name)
	}
}

func TestPreparesBuildTheWorldEachRouteNeeds(t *testing.T) {
	tests := []struct {
		action     string
		answers    map[string]string
		wantFields map[string]string
		wantDirs   []string
	}{
		{action: "client.delete", wantFields: map[string]string{"ClientID": "client-1"}},
		{action: "pair.code"},
		{action: "home.folder.delete", wantFields: map[string]string{"FolderID": "folder-1"}},
		{action: "home.folder.update", wantFields: map[string]string{"FolderID": "folder-1"}},
		{action: "home.terminal.delete", wantFields: map[string]string{"SessionID": "session-1"}},
		{action: "home.thread.attachment.complete"},
		{action: "home.thread.choice-answer", wantFields: map[string]string{"ChoiceID": "ask-1"}},
		{action: "home.thread.compact"},
		{action: "home.thread.retract", answers: map[string]string{"/home.thread.get": `{"data":{"working":true}}`}},
		{action: "home.thread.shell-stop"},
		{action: "home.thread.switch"},
		{action: "home.thread.terminal-wait-answer", wantFields: map[string]string{"AnswerID": "answer-1"}},
		{action: "git.action", wantFields: map[string]string{"RepoSpace": "space-2"}, wantDirs: []string{"RepoDir"}},
		{action: "extension.action", wantFields: map[string]string{"RepoSpace": "space-2"}},
	}
	for _, tc := range tests {
		t.Run(tc.action, func(t *testing.T) {
			provision, ok := storm.Provisions()[tc.action]
			require.True(t, ok)
			stub := provisioned()
			maps.Copy(stub.answers, tc.answers)
			env := storm.Env{Caller: stub, Resolver: stub}

			world, err := provision.Prepare(context.Background(), env, storm.World{SpaceID: "space-1", ThreadID: "thread-1", SpareDir: t.TempDir()})

			require.NoError(t, err)
			requireWorldFields(t, world, tc.wantFields)
			requireWorldDirs(t, world, tc.wantDirs)
		})
	}
}

func requireWorldDirs(
	t *testing.T,
	world storm.World,
	names []string,
) {
	t.Helper()
	fields := reflect.ValueOf(world)
	for _, name := range names {
		require.DirExists(t, fields.FieldByName(name).String(), name)
	}
}

func TestPrepareStopsWhenTheEngineRefuses(t *testing.T) {
	stub := &answeringEngine{answers: map[string]string{"/home.folder.create": `{"data":{}}`}}

	_, err := storm.Provisions()["home.folder.update"].Prepare(context.Background(), storm.Env{Caller: stub, Resolver: stub}, storm.World{})

	require.ErrorIs(t, err, storm.ErrSeed)
}
