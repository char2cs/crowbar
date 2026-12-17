package storm_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

type answeringEngine struct {
	answers map[string]string
	called  []string
}

func (e *answeringEngine) Resolve(
	_ engine.APIVersion,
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

func TestPreparesBuildTheWorldEachRouteNeeds(t *testing.T) {
	tests := []struct {
		action  string
		running bool
		check   func(t *testing.T, world storm.World)
	}{
		{action: "client.delete", check: func(t *testing.T, world storm.World) { require.Equal(t, "client-1", world.ClientID) }},
		{action: "pair.code"},
		{action: "home.folder.delete", check: func(t *testing.T, world storm.World) { require.Equal(t, "folder-1", world.FolderID) }},
		{action: "home.folder.update", check: func(t *testing.T, world storm.World) { require.Equal(t, "folder-1", world.FolderID) }},
		{action: "home.terminal.delete", check: func(t *testing.T, world storm.World) { require.Equal(t, "session-1", world.SessionID) }},
		{action: "home.thread.attachment.complete"},
		{action: "home.thread.choice-answer", check: func(t *testing.T, world storm.World) { require.Equal(t, "ask-1", world.ChoiceID) }},
		{action: "home.thread.compact"},
		{action: "home.thread.retract", running: true},
		{action: "home.thread.shell-stop"},
		{action: "home.thread.switch"},
		{action: "home.thread.terminal-wait-answer", check: func(t *testing.T, world storm.World) { require.Equal(t, "answer-1", world.AnswerID) }},
		{action: "git.action", check: func(t *testing.T, world storm.World) {
			require.Equal(t, "space-2", world.RepoSpace)
			require.DirExists(t, world.RepoDir)
		}},
		{action: "extension.action", check: func(t *testing.T, world storm.World) { require.Equal(t, "space-2", world.RepoSpace) }},
	}
	for _, tc := range tests {
		t.Run(tc.action, func(t *testing.T) {
			provision, ok := storm.Provisions()[tc.action]
			require.True(t, ok)
			stub := provisioned()
			if tc.running {
				stub.answers["/home.thread.get"] = `{"data":{"working":true}}`
			}
			env := storm.Env{Caller: stub, Resolver: stub}

			world, err := provision.Prepare(context.Background(), env, storm.World{SpaceID: "space-1", ThreadID: "thread-1", SpareDir: t.TempDir()})

			require.NoError(t, err)
			if tc.check != nil {
				tc.check(t, world)
			}
		})
	}
}

func TestPrepareStopsWhenTheEngineRefuses(t *testing.T) {
	stub := &answeringEngine{answers: map[string]string{"/home.folder.create": `{"data":{}}`}}

	_, err := storm.Provisions()["home.folder.update"].Prepare(context.Background(), storm.Env{Caller: stub, Resolver: stub}, storm.World{})

	require.ErrorIs(t, err, storm.ErrSeed)
}
