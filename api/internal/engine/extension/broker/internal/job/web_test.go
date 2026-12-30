package job_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

func served(
	t *testing.T,
	handle http.HandlerFunc,
) (
	f fixture,
	order work.Order,
) {
	t.Helper()
	srv := httptest.NewTLSServer(handle)
	t.Cleanup(srv.Close)
	address, err := url.Parse(srv.URL)
	require.NoError(t, err)
	order = work.Order{Owner: owner, Key: "k", Web: &work.Web{
		Method: http.MethodGet, URL: srv.URL, Hosts: []string{address.Hostname()},
	}}
	return readyFor(t, srv), order
}

func saying(
	status int,
	body string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func echoingHeaders(
	w http.ResponseWriter,
	r *http.Request,
) {
	_, _ = io.WriteString(w, r.Header.Get("X-Key")+" "+r.Header.Get("Accept-Encoding"))
}

func hanging(
	entered chan<- struct{},
) http.HandlerFunc {
	return func(
		_ http.ResponseWriter,
		r *http.Request,
	) {
		entered <- struct{}{}
		<-r.Context().Done()
	}
}

func TestWeb_SaysWhatTheAnswerWas(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   work.Result
	}{
		{"an answer in the 200s", http.StatusCreated, work.Result{Outcome: work.Done, Code: code(201), OutputBytes: 4}},
		{"any other answer", http.StatusNotFound, work.Result{
			Outcome: work.Failed, Code: code(404), Reason: "the answer was 404 Not Found", OutputBytes: 4,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, order := served(t, saying(tt.status, "body"))
			started := make(chan string, 1)

			got := <-f.start(t.Context(), order, started)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, "body", f.kept(t, work.Output))
			assert.Empty(t, f.kept(t, work.Log))
			assert.Equal(t, "k", <-started)
		})
	}
}

func TestWeb_PutsASecretInAHeaderAndHidesItFromTheAnswer(t *testing.T) {
	f, order := served(t, echoingHeaders)
	order.Web.Header = http.Header{"Accept-Encoding": {"br"}}
	order.Web.Secrets = []work.Secret{{Target: "x-key", Item: "token"}}

	got := f.run(t, order)

	require.Equal(t, work.Done, got.Outcome, got.Reason)
	assert.Equal(t, "*** gzip", f.kept(t, work.Output))
	assert.Equal(t, http.Header{"Accept-Encoding": {"br"}}, order.Web.Header, "the order is left as it was")
}

func TestWeb_RefusesASecretInAHeaderThatTravelsAnywhere(t *testing.T) {
	tests := []struct {
		name   string
		target string
	}{
		{"one a redirect keeps", "user-agent"},
		{"none", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, order := served(t, saying(http.StatusOK, ""))
			order.Web.Secrets = []work.Secret{{Target: tt.target, Item: "token"}}

			got := f.run(t, order)

			assert.Equal(t, work.Failed, got.Outcome)
			assert.Contains(t, got.Reason, "can't go in")
		})
	}
}

func TestWeb_AnAnswerOverTheLimitIsNotCutAndCalledWhole(t *testing.T) {
	f, order := served(t, saying(http.StatusOK, strings.Repeat("x", limit+1)))

	got := f.run(t, order)

	assert.Equal(t, work.Failed, got.Outcome)
	assert.Contains(t, got.Reason, "more than the 32 MiB")
}

func TestWeb_EndsAtItsTimeLimitOrWhenCancelled(t *testing.T) {
	entered := make(chan struct{}, 2)
	hang := hanging(entered)
	t.Run("the time limit", func(t *testing.T) {
		f, order := served(t, hang)
		order.Limit = time.Minute
		result := f.start(t.Context(), order, make(chan string, 1))
		armed := <-f.clock.armed
		<-entered

		armed.fire()

		assert.Equal(t, work.TimedOut, (<-result).Outcome)
	})
	t.Run("cancelled", func(t *testing.T) {
		f, order := served(t, hang)
		ctx, cancel := context.WithCancel(t.Context())
		result := f.start(ctx, order, make(chan string, 1))
		<-entered

		cancel()

		assert.Equal(t, work.Result{Outcome: work.Cancelled, Reason: "cancelled"}, <-result)
	})
}
