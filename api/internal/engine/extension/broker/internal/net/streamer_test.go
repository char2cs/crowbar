package net_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func streamer(
	srv *httptest.Server,
) (
	built brokernet.Streamer,
) {
	return brokernet.NewStreamer(transportOf(srv), listening{}, quiet())
}

func get(
	t *testing.T,
	srv *httptest.Server,
) (
	request fetch.Request,
) {
	t.Helper()
	return fetch.Request{Method: http.MethodGet, URL: srv.URL, Hosts: []string{hostOf(t, srv)}}
}

func answering(
	t *testing.T,
	handle http.HandlerFunc,
) (
	srv *httptest.Server,
) {
	t.Helper()
	srv = httptest.NewTLSServer(handle)
	t.Cleanup(srv.Close)
	return srv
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

func pausing(
	before string,
	held <-chan struct{},
	after string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = io.WriteString(w, before)
		_ = http.NewResponseController(w).Flush()
		<-held
		_, _ = io.WriteString(w, after)
	}
}

func TestNewStreamer_HandsOnTheBodyWhateverTheStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int
	}{
		{"an answer that is fine", http.StatusOK},
		{"an answer that is not", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := answering(t, saying(tt.status, "the body"))
			body := &strings.Builder{}

			status, err := streamer(srv).Stream(t.Context(), get(t, srv), body)

			require.NoError(t, err)
			assert.Equal(t, tt.status, status)
			assert.Equal(t, "the body", body.String())
		})
	}
}

type arriving chan string

func (a arriving) Write(
	piece []byte,
) (
	written int,
	err error,
) {
	a <- string(piece)
	return len(piece), nil
}

func TestNewStreamer_HandsOnEachPieceAsItArrives(t *testing.T) {
	held := make(chan struct{})
	srv := answering(t, pausing("first", held, "second"))
	body := make(arriving, 4)
	done := make(chan error, 1)

	request := get(t, srv)

	go func() {
		_, err := streamer(srv).Stream(t.Context(), request, body)
		done <- err
	}()

	assert.Equal(t, "first", <-body)
	close(held)
	require.NoError(t, <-done)
	assert.Equal(t, "second", <-body)
}

type refusingBody struct {
	err error
}

func (r refusingBody) Write(
	[]byte,
) (
	written int,
	err error,
) {
	return 0, r.err
}

func TestNewStreamer_Fails(t *testing.T) {
	refused := errors.New("no room")
	srv := answering(t, saying(http.StatusOK, "body"))
	tests := []struct {
		name   string
		change func(*fetch.Request)
		body   io.Writer
		want   error
	}{
		{"when the body can't be kept", func(*fetch.Request) {}, refusingBody{err: refused}, refused},
		{"for a host that was not granted", func(r *fetch.Request) { r.Hosts = []string{"other.test"} }, io.Discard, fault.ErrInvalid},
		{"for a request body that is too large", func(r *fetch.Request) { r.Body = make([]byte, 17<<20) }, io.Discard, fault.ErrInvalid},
		{"for a method that is none", func(r *fetch.Request) { r.Method = "a b" }, io.Discard, fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := get(t, srv)
			tt.change(&request)

			_, err := streamer(srv).Stream(t.Context(), request, tt.body)

			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestNewStreamer_EndsWithItsContext(t *testing.T) {
	stays := make(chan struct{})
	srv := answering(t, pausing("part", stays, ""))
	t.Cleanup(func() { close(stays) })
	ctx, cancel := context.WithCancel(t.Context())
	body := make(arriving, 4)
	go func() {
		<-body
		cancel()
	}()

	_, err := streamer(srv).Stream(ctx, get(t, srv), body)

	require.ErrorIs(t, err, context.Canceled)
}

func TestNewStreamer_TakesNoRequestBodyToAnotherHost(t *testing.T) {
	landing := answering(t, saying(http.StatusOK, ""))
	elsewhere := strings.Replace(landing.URL, "127.0.0.1", "localhost", 1)
	front := answering(t, http.RedirectHandler(elsewhere, http.StatusTemporaryRedirect).ServeHTTP)
	request := get(t, front)
	request.Method, request.Body, request.Hosts = http.MethodPost, []byte("key=1"), []string{fetch.AnyHost}

	_, err := streamer(front).Stream(t.Context(), request, io.Discard)

	require.ErrorContains(t, err, "request body")
}
