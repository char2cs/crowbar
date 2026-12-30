package hooklistener_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
)

const (
	routedBody = "routed"
	heldPath   = "/v1/runners/r/mcp/s"

	heldDeadline  = 3 * time.Second
	drainDeadline = 50 * time.Millisecond
)

var errPublish = errors.New("publish refused")

type fakePublisher struct {
	published []string
	err       error
}

func (f *fakePublisher) Publish(
	url string,
) error {
	f.published = append(f.published, url)
	return f.err
}

func newListener(
	t *testing.T,
	next http.Handler,
) (
	listener *hooklistener.Listener,
	publisher *fakePublisher,
) {
	t.Helper()
	publisher = &fakePublisher{}
	listener, err := hooklistener.Listen(t.Context(), next, publisher)
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	return listener, publisher
}

func TestListen_BindsLoopbackAndPublishesItsURL(t *testing.T) {
	l, publisher := newListener(t, http.NotFoundHandler())

	host, _, err := net.SplitHostPort(strings.TrimPrefix(l.URL(), "http://"))
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", host)
	assert.Equal(t, []string{l.URL()}, publisher.published)
}

func TestListen_PublishFailureReleasesThePort(t *testing.T) {
	publisher := &fakePublisher{err: errPublish}

	l, err := hooklistener.Listen(t.Context(), http.NotFoundHandler(), publisher)

	require.ErrorIs(t, err, errPublish)
	assert.Nil(t, l)
	require.Len(t, publisher.published, 1)
	var config net.ListenConfig
	again, err := config.Listen(t.Context(), "tcp", strings.TrimPrefix(publisher.published[0], "http://"))
	require.NoError(t, err)
	require.NoError(t, again.Close())
}

func TestServe_ForwardsAdmittedRoutesAndRefusesTheRest(t *testing.T) {
	l, _ := newListener(t, http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = io.WriteString(w, routedBody)
	}))
	go func() { _ = l.Serve() }()

	cases := []struct {
		name   string
		method string
		path   string
		status int
		routed bool
	}{
		{"hook", http.MethodPost, hookPath, http.StatusOK, true},
		{"mcp get", http.MethodGet, mcpPath, http.StatusOK, true},
		{"v0 hook", http.MethodPost, "/v0/projects/p1/home/chats/runners/seg-1/hooks/claude/tool_pre", http.StatusNotFound, false},
		{"stream", http.MethodGet, "/v1/stream", http.StatusNotFound, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tc.method, l.URL()+tc.path, nil)
			require.NoError(t, err)
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())

			assert.Equal(t, tc.status, resp.StatusCode)
			assert.Equal(t, tc.routed, string(body) == routedBody)
		})
	}
}

func TestShutdown_StopsServing(t *testing.T) {
	l, _ := newListener(t, http.NotFoundHandler())
	served := make(chan error, 1)
	go func() { served <- l.Serve() }()

	require.NoError(t, l.Shutdown(context.Background()))

	assert.ErrorIs(t, <-served, http.ErrServerClosed)
}

func TestClose_BeforeServeReleasesThePort(t *testing.T) {
	l, _ := newListener(t, http.NotFoundHandler())
	addr := strings.TrimPrefix(l.URL(), "http://")

	require.NoError(t, l.Close())

	var config net.ListenConfig
	again, err := config.Listen(t.Context(), "tcp", addr)
	require.NoError(t, err)
	require.NoError(t, again.Close())
}

func TestClose_AfterShutdownSucceeds(t *testing.T) {
	l, _ := newListener(t, http.NotFoundHandler())
	served := make(chan error, 1)
	go func() { served <- l.Serve() }()
	require.NoError(t, l.Shutdown(t.Context()))
	require.ErrorIs(t, <-served, http.ErrServerClosed)

	assert.NoError(t, l.Close())
}

func postHeld(
	t *testing.T,
	url string,
) (
	done <-chan error,
) {
	t.Helper()
	result := make(chan error, 1)
	go func() {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url+heldPath, nil)
		if err != nil {
			result <- err
			return
		}
		response, err := http.DefaultClient.Do(request)
		if err == nil {
			err = response.Body.Close()
		}
		result <- err
	}()
	return result
}

func deadlineContext(t *testing.T) (ctx context.Context) {
	t.Helper()
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(t.Context(), drainDeadline)
	t.Cleanup(cancel)
	return ctx
}

func canceledContext(t *testing.T) (ctx context.Context) {
	t.Helper()
	var cancel context.CancelFunc
	ctx, cancel = context.WithCancel(t.Context())
	cancel()
	return ctx
}

func serveInBackground(l *hooklistener.Listener) {
	go func() { _ = l.Serve() }()
}

func holdUntilDone(entered chan struct{}) http.Handler {
	return http.HandlerFunc(func(
		_ http.ResponseWriter,
		r *http.Request,
	) {
		close(entered)
		<-r.Context().Done()
	})
}

func requireReleased(
	t *testing.T,
	client <-chan error,
) {
	t.Helper()
	wait, cancelWait := context.WithTimeout(t.Context(), heldDeadline)
	defer cancelWait()
	select {
	case <-client:
	case <-wait.Done():
		t.Fatal("the held request outlived Shutdown")
	}
}

func TestShutdown_ReleasesHeldRequests(t *testing.T) {
	tests := []struct {
		name    string
		ctx     func(*testing.T) context.Context
		wantErr error
	}{
		{name: "deadline", ctx: deadlineContext},
		{name: "canceled context", ctx: canceledContext, wantErr: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entered := make(chan struct{})
			l, _ := newListener(t, holdUntilDone(entered))
			serveInBackground(l)
			client := postHeld(t, l.URL())
			<-entered

			err := l.Shutdown(tt.ctx(t))

			require.ErrorIs(t, err, tt.wantErr)
			requireReleased(t, client)
		})
	}
}

func TestShutdown_LetsARequestFinishWhileItDrains(t *testing.T) {
	entered := make(chan struct{})
	finish := make(chan struct{})
	l, _ := newListener(t, http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		close(entered)
		select {
		case <-finish:
			_, _ = io.WriteString(w, routedBody)
		case <-r.Context().Done():
		}
	}))
	go func() { _ = l.Serve() }()
	client := postHeld(t, l.URL())
	<-entered
	ctx, cancel := context.WithTimeout(t.Context(), heldDeadline)
	defer cancel()
	shutdown := make(chan error, 1)
	go func() { shutdown <- l.Shutdown(ctx) }()

	close(finish)

	require.NoError(t, <-client)
	require.NoError(t, <-shutdown)
}

func TestListener_AddrIsWhereItsURLPoints(t *testing.T) {
	l, _ := newListener(t, http.NotFoundHandler())

	assert.Equal(t, strings.TrimPrefix(l.URL(), "http://"), l.Addr().String())
}
