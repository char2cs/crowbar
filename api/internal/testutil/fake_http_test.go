package testutil

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRequest(
	t *testing.T,
	method string,
	url string,
	body string,
) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, url, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer x")
	return req
}

func fetch(
	t *testing.T,
	method string,
	url string,
	body string,
) (
	status int,
	text string,
) {
	t.Helper()
	resp, err := http.DefaultClient.Do(newRequest(t, method, url, body))
	require.NoError(t, err)
	defer func() { assert.NoError(t, resp.Body.Close()) }()
	got, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(got)
}

func TestFakeHTTP_Route(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"routed request answers its route", http.MethodPost, "/a", http.StatusCreated, "made"},
		{"unrouted request is not found", http.MethodGet, "/missing", http.StatusNotFound, "404 page not found\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewFakeHTTP(t)
			f.Route(http.MethodPost, "/a", http.StatusCreated, "made")

			status, text := fetch(t, tt.method, f.URL+tt.path, "payload")

			assert.Equal(t, tt.wantStatus, status)
			assert.Equal(t, tt.wantBody, text)
			assert.Equal(t, []RecordedRequest{{Method: tt.method, Path: tt.path, Body: "payload", HasAuth: true}}, f.Requests())
		})
	}
}

func openStream(
	t *testing.T,
	f *FakeHTTP,
) io.ReadCloser {
	t.Helper()
	resp, err := http.DefaultClient.Do(newRequest(t, http.MethodGet, f.URL+"/events", ""))
	require.NoError(t, err)
	<-f.StreamOpened()
	return resp.Body
}

func assertStreamed(
	t *testing.T,
	emit func(f *FakeHTTP),
	want string,
) {
	t.Helper()
	f := NewFakeHTTP(t)
	f.StreamAt("/events")
	body := openStream(t, f)
	defer func() { assert.NoError(t, body.Close()) }()

	emit(f)
	buf := make([]byte, len(want))
	_, err := io.ReadFull(body, buf)
	require.NoError(t, err)
	assert.Equal(t, want, string(buf))

	f.DropStream()
	rest, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Empty(t, rest)
}

func TestFakeHTTP_Stream(t *testing.T) {
	tests := []struct {
		name string
		emit func(f *FakeHTTP)
		want string
	}{
		{"event is framed", func(f *FakeHTTP) { f.Event("1", "ping", "{}") }, "id: 1\nevent: ping\ndata: {}\n\n"},
		{"raw frame is passed through", func(f *FakeHTTP) { f.Emit(": hi\n\n") }, ": hi\n\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertStreamed(t, tt.emit, tt.want) })
	}
}
