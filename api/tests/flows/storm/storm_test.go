package storm_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

type stubEngine struct {
	spaces   []string
	answers  map[string]client.Response
	rerun    bool
	failSeed bool
}

func fixedDir() (
	string,
	error,
) {
	return "/tmp/dir", nil
}

func (e *stubEngine) Resolve(
	_ daemon.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: "POST", Path: "/" + action}, nil
}

func (e *stubEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	switch request.Path {
	case "/space.list":
		return client.Response{Status: http.StatusOK, Body: []byte(`{"data":[` + e.listed() + `]}`)}, nil
	case "/space.create":
		return e.seedSpace(), nil
	case "/probe":
		return e.probe(request.Header.Get("Idempotency-Key")), nil
	}
	return client.Response{Status: 201, Body: []byte(`{"data":{}}`)}, nil
}

func (e *stubEngine) seedSpace() client.Response {
	if e.failSeed {
		return client.Response{Status: 500, Body: []byte(`boom`)}
	}
	e.spaces = append(e.spaces, "seed")
	return client.Response{Status: 201, Body: []byte(`{"data":{"id":"seed"}}`)}
}

func (e *stubEngine) probe(
	key string,
) (
	answer client.Response,
) {
	if stored, held := e.answers[key]; held && !e.rerun {
		return stored
	}
	id := fmt.Sprintf("extra-%d", len(e.spaces))
	e.spaces = append(e.spaces, id)
	answer = client.Response{Status: 201, Body: []byte(`{"data":{"id":"` + id + `"}}`)}
	e.answers[key] = answer
	return answer
}

func (e *stubEngine) listed() string {
	items := make([]string, 0, len(e.spaces))
	for _, id := range e.spaces {
		items = append(items, `{"id":"`+id+`"}`)
	}
	return strings.Join(items, ",")
}

func envOf(
	stub *stubEngine,
) storm.Env {
	return storm.Env{Caller: stub, Resolver: stub, NewDir: fixedDir}
}

func TestStorm(t *testing.T) {
	probe := noArgs
	tests := []struct {
		name    string
		stub    *stubEngine
		wantErr []error
	}{
		{name: "a replayed key stores one effect", stub: &stubEngine{answers: map[string]client.Response{}}},
		{name: "a rerun handler is caught", stub: &stubEngine{answers: map[string]client.Response{}, rerun: true}, wantErr: []error{storm.ErrDiverged, storm.ErrEffect}},
		{name: "a refused seed stops the storm", stub: &stubEngine{answers: map[string]client.Response{}, failSeed: true}, wantErr: []error{storm.ErrSeed}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := storm.Storm(context.Background(), envOf(tc.stub), storm.Route{Action: "probe"}, probe)
			requireEveryError(t, err, tc.wantErr)
		})
	}
}

func TestSeed(t *testing.T) {
	stub := &stubEngine{answers: map[string]client.Response{}}
	world, err := storm.Seed(context.Background(), envOf(stub))
	require.NoError(t, err)
	require.Equal(t, "seed", world.SpaceID)
	require.Equal(t, "/tmp/dir", world.SpaceDir)
	require.NotEmpty(t, world.ThreadID)
}

func TestEveryMutatingRouteTwiceWithOneKeyHasOneEffect(t *testing.T) {
	routes, err := storm.MutatingRoutes(os.DirFS("../binding"))
	require.NoError(t, err)
	cases := storm.Cases()
	require.NoError(t, storm.CheckCovered(routes, cases))
	for script, group := range byProvider(routes) {
		t.Run("provider "+script, func(t *testing.T) {
			env := envOver(t, startRig(t, rigConfig(t, script)))
			stormEveryRoute(t, env, group, cases)
		})
	}
}

func stormEveryRoute(
	t *testing.T,
	env storm.Env,
	routes []storm.Route,
	cases map[string]storm.Args,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Minute)
	defer cancel()
	for _, route := range routes {
		t.Run(route.Action, func(t *testing.T) {
			require.NoError(t, storm.Storm(ctx, env, route, cases[route.Action]))
		})
	}
}

func byProvider(
	routes []storm.Route,
) (
	grouped map[string][]storm.Route,
) {
	grouped = map[string][]storm.Route{}
	for _, route := range routes {
		script := storm.Provisions()[route.Action].Provider
		grouped[script] = append(grouped[script], route)
	}
	return grouped
}

func TestReached(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		wantErrs []error
	}{
		{name: "created", status: http.StatusCreated},
		{name: "no content", status: http.StatusNoContent},
		{name: "bad request", status: http.StatusBadRequest, wantErrs: []error{storm.ErrNotReached}},
		{name: "not found", status: http.StatusNotFound, wantErrs: []error{storm.ErrNotReached}},
		{name: "server error", status: http.StatusInternalServerError, wantErrs: []error{storm.ErrNotReached}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := storm.Reached("probe", client.Response{Status: tc.status})
			requireEveryError(t, err, tc.wantErrs)
		})
	}
}
