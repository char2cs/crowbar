package storm_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

var errFeed = errors.New("closed")

type putEngine struct {
	value   int
	growing bool
}

func (e *putEngine) Resolve(
	_ engine.APIVersion,
	action string,
	_ map[string]any,
) (
	binding.Request,
	error,
) {
	return binding.Request{Method: "PUT", Path: "/" + action}, nil
}

func (e *putEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	switch request.Path {
	case "/space.create":
		return client.Response{Status: 201, Body: []byte(`{"data":{"id":"seed"}}`)}, nil
	case "/probe":
		if e.growing {
			e.value++
		} else {
			e.value = 1
		}
		return client.Response{Status: http.StatusOK, Body: []byte(`{}`)}, nil
	case "/probe.get":
		return client.Response{Status: http.StatusOK, Body: []byte(fmt.Sprintf(`{"value":%d}`, e.value))}, nil
	}
	return client.Response{Status: 201, Body: []byte(`{"data":{}}`)}, nil
}

type countingFeed struct {
	settles []int
	next    int
	err     error
}

func (f *countingFeed) Settle(
	context.Context,
) (
	int,
	error,
) {
	if f.err != nil {
		return 0, f.err
	}
	changes := f.settles[f.next]
	f.next++
	return changes, nil
}

func (f *countingFeed) Close() error {
	return nil
}

func TestStormPut(t *testing.T) {
	put := storm.Replace{Args: func(storm.World) map[string]any { return nil }, Read: "probe.get"}
	tests := []struct {
		name    string
		engine  *putEngine
		feed    *countingFeed
		wantErr []error
	}{
		{name: "a replacing write applied twice changes nothing", engine: &putEngine{}, feed: &countingFeed{settles: []int{0, 3, 0, 0}}},
		{name: "a second write that changes state is caught", engine: &putEngine{growing: true}, feed: &countingFeed{settles: []int{0, 3, 0, 0}}, wantErr: []error{storm.ErrEffect}},
		{name: "a second change event is caught", engine: &putEngine{}, feed: &countingFeed{settles: []int{0, 3, 0, 2}}, wantErr: []error{storm.ErrChangeEvent}},
		{name: "a stream that never goes quiet stops the storm", engine: &putEngine{}, feed: &countingFeed{settles: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}}, wantErr: []error{storm.ErrNotQuiet}},
		{name: "an unreadable feed stops the storm", engine: &putEngine{}, feed: &countingFeed{err: errFeed}, wantErr: []error{errFeed}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := storm.Env{
				Caller:   tc.engine,
				Resolver: tc.engine,
				NewDir:   func() (string, error) { return "/tmp/dir", nil },
				Watch:    func(context.Context, []string) (storm.Feed, error) { return tc.feed, nil },
			}

			err := storm.StormPut(context.Background(), env, storm.Route{Action: "probe"}, put)

			if len(tc.wantErr) == 0 {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			for _, want := range tc.wantErr {
				require.ErrorIs(t, err, want)
			}
		})
	}
}

func TestStormPutStopsWhenTheFeedCannotOpen(t *testing.T) {
	stub := &putEngine{}
	env := storm.Env{
		Caller:   stub,
		Resolver: stub,
		NewDir:   func() (string, error) { return "/tmp/dir", nil },
		Watch:    func(context.Context, []string) (storm.Feed, error) { return nil, errors.New("no stream") },
	}

	err := storm.StormPut(context.Background(), env, storm.Route{Action: "probe"}, storm.Replace{Args: func(storm.World) map[string]any { return nil }})

	require.ErrorContains(t, err, "no stream")
}

func TestEveryReplacingRouteTwiceHasTheSameStateAndNoSecondChangeEvent(t *testing.T) {
	routes, err := storm.ReplacingRoutes(os.DirFS("../binding"))
	require.NoError(t, err)
	cases := storm.ReplaceCases()
	require.NoError(t, storm.CheckReplacingCovered(routes, cases))
	rig := startRig(t, storm.Config{})
	env := envOver(t, rig)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	for _, route := range routes {
		t.Run(route.Action, func(t *testing.T) {
			require.NoError(t, storm.StormPut(ctx, env, route, cases[route.Action]))
		})
	}
}
