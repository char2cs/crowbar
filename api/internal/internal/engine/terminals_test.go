package engine_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/internal/engine"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	daemon "github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/option"
)

func TestRestoreTerminals(t *testing.T) {
	dir := t.TempDir()
	first := startedOn(t, dir)
	space := posted(t, first, "/v1/spaces", `{"name":"Demo","path":"`+t.TempDir()+`"}`, "id")
	thread := "6c9f2f0e-7d0b-4d6c-9a57-0c9f2f7a1b11"
	posted(t, first, "/v1/spaces/"+space+"/threads", `{"id":"`+thread+`","surface":"chat"}`, "")
	inSpace := posted(t, first, "/v1/spaces/"+space+"/terminals", `{}`, "sessionId")
	inThread := posted(t, first, "/v1/threads/"+thread+"/terminals", `{}`, "sessionId")
	row := posted(t, first, "/v1/spaces/"+space+"/folders", `{"name":"Row"}`, "id")
	inRow := posted(t, first, "/v1/spaces/"+space+"/folders/"+row+"/terminals", `{}`, "sessionId")
	assert.NotContains(t, fetched(t, first, "/v1/spaces/"+space+"/terminals"), inRow)
	first.Close()

	second := startedOn(t, dir)
	t.Cleanup(second.Close)

	assert.Contains(t, fetched(t, second, "/v1/spaces/"+space+"/terminals"), inSpace)
	assert.Contains(t, fetched(t, second, "/v1/threads/"+thread+"/terminals"), inThread)
	assert.Contains(t, fetched(t, second, "/v1/spaces/"+space+"/folders/"+row+"/terminals"), inRow)
}

func startedOn(
	t *testing.T,
	dir string,
) (
	c *daemon.Container,
) {
	t.Helper()
	c, err := daemon.New(context.Background(), "tcp://127.0.0.1:0", nil, option.WithHomeDir(dir))
	require.NoError(t, err)
	return c
}

func posted(
	t *testing.T,
	c *daemon.Container,
	path string,
	body string,
	field string,
) (
	value string,
) {
	t.Helper()
	res := answered(t, c, http.MethodPost, path, body)
	defer func() { require.NoError(t, res.Body.Close()) }()
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Less(t, res.StatusCode, http.StatusMultipleChoices, string(raw))
	var envelope struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &envelope))
	value, _ = envelope.Data[field].(string)
	return value
}

func fetched(
	t *testing.T,
	c *daemon.Container,
	path string,
) (
	body string,
) {
	t.Helper()
	res := answered(t, c, http.MethodGet, path, "")
	defer func() { require.NoError(t, res.Body.Close()) }()
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return string(raw)
}

func answered(
	t *testing.T,
	c *daemon.Container,
	method string,
	path string,
	body string,
) (
	res *http.Response,
) {
	t.Helper()
	url := "http://" + strings.TrimPrefix(c.Address(), "tcp://") + path
	request, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(request)
	require.NoError(t, err)
	return res
}

func TestOwnerIsAbsent(t *testing.T) {
	cases := []struct {
		name   string
		owner  domainterminal.Owner
		answer error
		absent bool
	}{
		{name: "a thread that is there", owner: domainterminal.Owner{ThreadID: "t1"}},
		{name: "a thread that does not exist", owner: domainterminal.Owner{ThreadID: "t1"}, answer: problem.ErrNotFound, absent: true},
		{name: "a thread the store cannot answer for", owner: domainterminal.Owner{ThreadID: "t1"}, answer: errStoreBusy},
		{name: "a Space that does not exist", owner: domainterminal.Owner{SpaceID: "s1"}, answer: problem.ErrNotFound, absent: true},
		{name: "a Space the store cannot answer for", owner: domainterminal.Owner{SpaceID: "s1"}, answer: errStoreBusy},
		{name: "a row that is there", owner: domainterminal.Owner{SpaceID: "s1", FolderID: "r1"}},
		{name: "a row that does not exist", owner: domainterminal.Owner{SpaceID: "s1", FolderID: "r1"}, answer: problem.ErrNotFound, absent: true},
		{name: "a row the store cannot answer for", owner: domainterminal.Owner{SpaceID: "s1", FolderID: "r1"}, answer: errStoreBusy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			absent := engine.OwnerIsAbsent(threadAnswering(tc.answer), spaceAnswering(tc.answer), spaceAnswering(tc.answer))

			assert.Equal(t, tc.absent, absent(t.Context(), tc.owner))
		})
	}
}

var errStoreBusy = errors.New("database is locked")

func threadAnswering(
	answer error,
) func(context.Context, string) (domainplace.Terminal, error) {
	return func(
		context.Context,
		string,
	) (
		domainplace.Terminal,
		error,
	) {
		return domainplace.Terminal{}, answer
	}
}

func spaceAnswering(
	answer error,
) func(context.Context, string) (string, error) {
	return func(
		context.Context,
		string,
	) (
		string,
		error,
	) {
		return "", answer
	}
}
