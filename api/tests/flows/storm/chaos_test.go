package storm_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/storm/rig"
)

type flakyEngine struct {
	mu       sync.Mutex
	statuses []int
	calls    map[string]int
	stored   map[string]client.Response
}

func newFlakyEngine(
	statuses ...int,
) *flakyEngine {
	return &flakyEngine{statuses: statuses, calls: map[string]int{}, stored: map[string]client.Response{}}
}

func (f *flakyEngine) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := request.Header.Get("Idempotency-Key")
	if answer, held := f.stored[key]; held {
		return answer, nil
	}
	attempt := f.calls[key]
	f.calls[key]++
	if attempt >= len(f.statuses) {
		answer := client.Response{Status: 201, Body: []byte(key)}
		f.stored[key] = answer
		return answer, nil
	}
	return client.Response{Status: f.statuses[attempt]}, nil
}

type countingHost struct {
	mu    sync.Mutex
	kills int
	err   error
}

func (h *countingHost) Kill(
	context.Context,
) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.kills++
	return h.err
}

func requests(
	keys ...string,
) (
	keyed []disrupt.Keyed,
) {
	for _, key := range keys {
		keyed = append(keyed, disrupt.Keyed{Request: binding.Request{Method: "POST", Path: "/v1/spaces"}, Key: key})
	}
	return keyed
}

var errNoEngine = errors.New("no engine")

func TestChaos(t *testing.T) {
	tests := []struct {
		name      string
		engine    *flakyEngine
		host      *countingHost
		deadline  time.Duration
		wantKills int
		wantErr   error
	}{
		{name: "requests retried through restarts settle on one stored answer", engine: newFlakyEngine(503, 409), host: &countingHost{}, deadline: time.Minute, wantKills: 3},
		{name: "a request that never settles is reported", engine: newFlakyEngine(slices.Repeat([]int{503}, 1<<16)...), host: &countingHost{}, deadline: 20 * time.Millisecond, wantErr: storm.ErrUnsettled},
		{name: "a failed kill is reported", engine: newFlakyEngine(), host: &countingHost{err: errNoEngine}, deadline: time.Minute, wantErr: errNoEngine},
		{name: "a request that settles on a failure answer is reported", engine: newFlakyEngine(404), host: &countingHost{}, deadline: time.Minute, wantErr: storm.ErrRejected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tc.deadline)
			defer cancel()
			load := disrupt.Workload{
				Caller:   tc.engine,
				Host:     tc.host,
				Schedule: disrupt.NewSchedule(5, 3, time.Millisecond),
				Requests: requests("a", "b", "c"),
				Every:    time.Millisecond,
			}
			outcome, err := storm.Chaos(ctx, load)
			require.ErrorIs(t, err, tc.wantErr)
			requireSettledAnswers(t, outcome, tc.wantErr, tc.wantKills)
		})
	}
}

func requireSettledAnswers(
	t *testing.T,
	outcome disrupt.Outcome,
	wantErr error,
	wantKills int,
) {
	t.Helper()
	if wantErr != nil {
		return
	}
	require.Equal(t, wantKills, outcome.Kills)
	require.Equal(t, []byte("a"), outcome.Answers[0].Body)
	require.Equal(t, []byte("c"), outcome.Answers[2].Body)
}

const (
	chaosRequests = 12
	chaosKills    = 3
	chaosGap      = 2 * time.Second
	chaosDeadline = 10 * time.Minute
	chaosEvery    = 250 * time.Millisecond
)

func TestChaosKill9AtRandomPointsLeavesOneEffectPerKey(t *testing.T) {
	seed, err := disrupt.SeedFrom(os.Getenv, func() uint64 { return uint64(time.Now().UnixNano()) })
	require.NoError(t, err)
	schedule := disrupt.NewSchedule(seed, chaosKills, chaosGap)
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("chaos schedule, replay with the seed: %s", schedule)
		}
	})
	rig := double.StartRig(t, rig.Config{})
	ctx, cancel := context.WithTimeout(context.Background(), chaosDeadline)
	defer cancel()

	load := disrupt.Workload{Caller: rig, Host: rig, Schedule: schedule, Every: chaosEvery}
	names := make([]string, 0, chaosRequests)
	for index := range chaosRequests {
		dir, dirErr := double.SpaceDir(t)
		require.NoError(t, dirErr)
		name := fmt.Sprintf("chaos-%d-%d", seed, index)
		request, resolveErr := rig.Resolve(daemon.V1, "space.create", map[string]any{"name": name, "path": dir})
		require.NoError(t, resolveErr)
		load.Requests = append(load.Requests, disrupt.Keyed{Request: request, Key: uuid.NewString()})
		names = append(names, name)
	}

	outcome, err := storm.Chaos(ctx, load)

	require.NoError(t, err)
	require.Equal(t, chaosKills, outcome.Kills)
	require.NoError(t, rig.Healthy(ctx))
	list, err := rig.Resolve(daemon.V1, "space.list", nil)
	require.NoError(t, err)
	listed, err := rig.Do(ctx, list)
	require.NoError(t, err)
	for _, name := range names {
		count, namedErr := prepare.Named(listed.Body, name)
		require.NoError(t, namedErr)
		require.Equal(t, 1, count, "space %s is listed once", name)
	}
}
