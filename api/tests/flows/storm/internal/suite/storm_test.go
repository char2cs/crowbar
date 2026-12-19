package suite_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

type stubEngine struct {
	spaces   []string
	answers  map[string]client.Response
	rerun    bool
	failSeed bool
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
) link.Env {
	return link.Env{Caller: stub, Resolver: stub, NewDir: double.FixedDir}
}

func TestStorm(t *testing.T) {
	probe := double.NoArgs
	tests := []struct {
		name    string
		stub    *stubEngine
		wantErr []error
	}{
		{name: "a replayed key stores one effect", stub: &stubEngine{answers: map[string]client.Response{}}},
		{name: "a rerun handler is caught", stub: &stubEngine{answers: map[string]client.Response{}, rerun: true}, wantErr: []error{link.ErrDiverged, link.ErrEffect}},
		{name: "a refused seed stops the storm", stub: &stubEngine{answers: map[string]client.Response{}, failSeed: true}, wantErr: []error{suite.ErrSeed}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := suite.Storm(context.Background(), envOf(tc.stub), route.Route{Action: "probe"}, probe)
			double.RequireEveryError(t, err, tc.wantErr)
		})
	}
}

func TestSeed(t *testing.T) {
	stub := &stubEngine{answers: map[string]client.Response{}}
	world, err := suite.Seed(context.Background(), envOf(stub))
	require.NoError(t, err)
	require.Equal(t, "seed", world.SpaceID)
	require.Equal(t, "/tmp/dir", world.SpaceDir)
	require.NotEmpty(t, world.ThreadID)
}

func TestEveryMutatingRouteTwiceWithOneKeyHasOneEffect(t *testing.T) {
	routes, err := route.MutatingRoutes(double.Tables())
	require.NoError(t, err)
	cases := suite.Cases()
	require.NoError(t, suite.CheckCovered(routes, cases))
	for script, group := range byProvider(routes) {
		t.Run("provider "+script, func(t *testing.T) {
			env := double.EnvOver(t, double.StartRig(t, double.RigConfig(t, script)))
			stormEveryRoute(t, env, group, cases)
		})
	}
}

func stormEveryRoute(
	t *testing.T,
	env link.Env,
	routes []route.Route,
	cases map[string]scene.Args,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Minute)
	defer cancel()
	for _, route := range routes {
		t.Run(route.Action, func(t *testing.T) {
			require.NoError(t, suite.Storm(ctx, env, route, cases[route.Action]))
		})
	}
}

func byProvider(
	routes []route.Route,
) (
	grouped map[string][]route.Route,
) {
	grouped = map[string][]route.Route{}
	for _, route := range routes {
		script := suite.Provisions()[route.Action].Provider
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
		{name: "bad request", status: http.StatusBadRequest, wantErrs: []error{suite.ErrNotReached}},
		{name: "not found", status: http.StatusNotFound, wantErrs: []error{suite.ErrNotReached}},
		{name: "server error", status: http.StatusInternalServerError, wantErrs: []error{suite.ErrNotReached}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := suite.Reached("probe", client.Response{Status: tc.status})
			double.RequireEveryError(t, err, tc.wantErrs)
		})
	}
}
