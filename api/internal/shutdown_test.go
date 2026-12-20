package internal

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestClose_ReleasesTheHomeLock(t *testing.T) {
	for name, layout := range map[string]string{"serving": "", "halted": "9\n"} {
		t.Run(name, func(t *testing.T) {
			closeAndReopen(t, layout)
		})
	}
}

func closeAndReopen(
	t *testing.T,
	layout string,
) {
	t.Helper()
	h := testutil.FixtureHome(t)
	if layout != "" {
		testutil.WriteFile(t, h, "LAYOUT", layout)
	}
	c, err := New(t.Context(), "unix://"+testutil.ShortSocket(t), nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)

	c.Close()

	again, err := New(t.Context(), "unix://"+testutil.ShortSocket(t), nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	again.Close()
}

func TestClose_SecondCloseIsANoOp(t *testing.T) {
	h := testutil.FixtureHome(t)
	c, err := New(t.Context(), "unix://"+testutil.ShortSocket(t), nil, option.WithHomeDir(h.Root()))
	require.NoError(t, err)
	warnings := testutil.CaptureLog(t, func(r slog.Record) bool { return r.Message == "internal: close" })

	c.Close()
	c.Close()

	assert.Empty(t, warnings)
}

func TestClose_ClosesOnlyWhatWasBuilt(t *testing.T) {
	tests := map[string]struct {
		built []string
		want  []string
	}{
		"nothing built":  {built: nil, want: nil},
		"two built":      {built: []string{"adapter", "bus"}, want: []string{"close bus", "close adapter"}},
		"closed once":    {built: []string{"adapter"}, want: []string{"close adapter"}},
		"every step too": {built: []string{"one", "two", "three"}, want: []string{"close three", "close two", "close one"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			j := &journal{}
			c := &Container{exposure: exposure.New(exposure.Config{}), server: &http.Server{}, stack: openedStack(t, j, tc.built...)}

			c.Close()
			c.Close()

			assert.Equal(t, tc.want, j.closes())
		})
	}
}

func TestRun_ShutsDownHTTPThenEnginesInReverse(t *testing.T) {
	j := &journal{}
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	c := NewServing(t, &http.Server{Handler: http.NewServeMux()}, ln)
	c.stack.opened = openedStack(t, j, "adapter", "bus", "extension").opened
	probe := func(ctx context.Context) error {
		conn, dialErr := (&net.Dialer{}).DialContext(ctx, "tcp", ln.Addr().String())
		if dialErr == nil {
			_ = conn.Close()
			j.events = append(j.events, "close probe: http still serving")
		}
		return nil
	}
	c.stack.opened = append(c.stack.opened, opened{name: "probe", close: probe})
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+ln.Addr().String(), nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.NoError(t, c.Run(ctx))

	assert.Equal(t, []string{"close extension", "close bus", "close adapter"}, j.closes())
	assert.NotContains(t, j.events, "close probe: http still serving")
}

func TestRun_ReturnsEveryEngineCloseFailure(t *testing.T) {
	j := &journal{}
	c := NewServing(t, &http.Server{Handler: http.NewServeMux()})
	c.stack.opened = openedStack(t, j, "adapter", "bus").opened
	c.stack.opened = append(c.stack.opened, opened{name: "failing", close: failClose})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := c.Run(ctx)

	require.ErrorIs(t, err, errStepFailed)
	assert.Equal(t, []string{"close bus", "close adapter"}, j.closes())
}

func TestRun_LeavesNoServingGoroutineBehind(t *testing.T) {
	c := NewServing(t, &http.Server{Handler: http.NewServeMux()})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.NoError(t, c.Run(ctx))

	require.Eventually(t, func() bool {
		var dump strings.Builder
		require.NoError(t, pprof.Lookup("goroutine").WriteTo(&dump, 1))
		return !strings.Contains(dump.String(), "(*Container).serve")
	}, 5*time.Second, 10*time.Millisecond)
}

func openedStack(
	t *testing.T,
	j *journal,
	names ...string,
) *stack {
	t.Helper()
	steps := make([]step, len(names))
	for i, name := range names {
		steps[i] = j.step(name, nil)
	}
	s, err := openStack(t.Context(), env{}, steps)
	require.NoError(t, err)
	j.events = nil
	return s
}

func failClose(
	context.Context,
) error {
	return errStepFailed
}

func (j *journal) closes() (closes []string) {
	for _, event := range j.events {
		if strings.HasPrefix(event, "close ") {
			closes = append(closes, event)
		}
	}
	return closes
}
