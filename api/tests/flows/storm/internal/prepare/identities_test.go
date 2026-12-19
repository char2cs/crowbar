package prepare_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

type actionResolver struct{ err error }

func (r actionResolver) Resolve(
	_ daemon.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: "GET", Path: "/" + action}, r.err
}

type listingCaller struct {
	replies map[string]client.Response
	err     error
}

func (c listingCaller) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	return c.replies[request.Path], c.err
}

func TestIdentities(t *testing.T) {
	replies := map[string]client.Response{
		"/space.list":       {Status: http.StatusOK, Body: []byte(`{"data":[{"id":"s2","name":"x","folders":[{"id":"f1"}]},{"id":"s1"}]}`)},
		"/home.thread.list": {Status: http.StatusOK, Body: []byte(`{"data":{"items":[{"id":"t1"},{"id":"t1"}]}}`)},
		"/home.folder.list": {Status: 404, Body: []byte(`not json`)},
		"/home.file.tree":   {Status: http.StatusOK, Body: []byte(`{"entries":[{"path":"b.md","name":"b.md"},{"path":"a.md","name":"a.md"}]}`)},
		"/extension.list":   {Status: http.StatusOK, Body: []byte(`[{"id":"git","enabled":true}]`)},
		"/client.list":      {Status: http.StatusOK, Body: []byte(`[{"id":"c1"}]`)},
	}
	tests := []struct {
		name     string
		caller   listingCaller
		resolver actionResolver
		want     []string
		wantErr  error
	}{
		{
			name:     "ids of every listing, sorted and unique, with each status",
			caller:   listingCaller{replies: replies},
			resolver: actionResolver{},
			want: []string{
				"space.list:200", "space.list f1", "space.list s1", "space.list s2",
				"home.thread.list:200", "home.thread.list t1",
				"home.folder.list:404",
				"home.file.tree:200", "home.file.tree a.md", "home.file.tree b.md",
				"home.terminal.list:0",
				"extension.list:200", `extension.list [{"id":"git","enabled":true}]`,
				"client.list:200", "client.list c1",
				"settings.chat.descriptors:0",
			},
		},
		{name: "a call that fails is an error", caller: listingCaller{err: errors.New("down")}, resolver: actionResolver{}, wantErr: errors.New("down")},
		{name: "an unresolvable action is an error", caller: listingCaller{replies: replies}, resolver: actionResolver{err: binding.ErrUnknownAction}, wantErr: binding.ErrUnknownAction},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := link.Env{Caller: tc.caller, Resolver: tc.resolver}
			got, err := prepare.Identities(context.Background(), env, scene.World{SpaceID: "s1"})
			requireResultOrError(t, tc.want, got, err, tc.wantErr)
		})
	}
}

func TestNamed(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    int
		wantErr error
	}{
		{name: "counts every object with the name", body: `{"data":[{"name":"a"},{"name":"b","folders":[{"name":"a"}]}]}`, want: 2},
		{name: "none", body: `{"data":[]}`},
		{name: "not json", body: `nope`, wantErr: errFailure},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prepare.Named([]byte(tc.body), "a")
			requireResultOrFailure(t, tc.want, got, err, tc.wantErr)
		})
	}
}

func TestFolderStates(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    []string
		wantErr error
	}{
		{name: "one kind per folder", body: `{"data":{"folders":[{"state":{"kind":"ready"}},{"state":{"kind":"failed"}}]}}`, want: []string{"ready", "failed"}},
		{name: "no folders", body: `{"data":{"folders":[]}}`},
		{name: "not json", body: `nope`, wantErr: errFailure},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prepare.FolderStates([]byte(tc.body))
			requireResultOrFailure(t, tc.want, got, err, tc.wantErr)
		})
	}
}

func TestRepoFolder(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    string
		wantErr error
	}{
		{name: "the folder without a parent", body: `{"data":{"folders":[{"id":"w","parentId":"r"},{"id":"r","parentId":null}]}}`, want: "r"},
		{name: "none without a parent", body: `{"data":{"folders":[{"id":"w","parentId":"r"}]}}`, wantErr: prepare.ErrNoRepoFolder},
		{name: "empty tree", body: `{"data":{"folders":[]}}`, wantErr: prepare.ErrNoRepoFolder},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := prepare.RepoFolder([]byte(tc.body))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
	_, err := prepare.RepoFolder([]byte(`nope`))
	require.Error(t, err)
}

func TestObserve(t *testing.T) {
	caller := listingCaller{replies: map[string]client.Response{"/settings.chat.permission-level.get": {Status: http.StatusOK, Body: []byte(`{"level":"trusted"}`)}}}
	env := link.Env{Caller: caller, Resolver: actionResolver{}}

	got, err := prepare.Observe(context.Background(), env, "settings.chat.permission-level.get", nil)

	require.NoError(t, err)
	require.Equal(t, []string{"settings.chat.permission-level.get:200", `settings.chat.permission-level.get {"level":"trusted"}`}, got)
}

func TestObserveIgnoresTheVersionACleanReapplyBumps(t *testing.T) {
	read := func(version string) []string {
		body := `{"data":{"level":"trusted","version":` + version + `,"avatarUrl":"/icon?v=` + version + `","threads":[{"version":` + version + `}]}}`
		caller := listingCaller{replies: map[string]client.Response{"/thread.get": {Status: http.StatusOK, Body: []byte(body)}}}

		got, err := prepare.Observe(context.Background(), link.Env{Caller: caller, Resolver: actionResolver{}}, "thread.get", nil)

		require.NoError(t, err)
		return got
	}

	require.Equal(t, read("1"), read("2"))
}

var errFailure = errors.New("any failure")

func requireResultOrError[T any](
	t *testing.T,
	want T,
	got T,
	err error,
	wantErr error,
) {
	t.Helper()
	if wantErr != nil {
		require.ErrorContains(t, err, wantErr.Error())
		return
	}
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func requireResultOrFailure[T any](
	t *testing.T,
	want T,
	got T,
	err error,
	wantFailure error,
) {
	t.Helper()
	if wantFailure != nil {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, want, got)
}
