package runner_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
)

var errBoom = errors.New("boom")

func TestServeHook_ReplyShapes(t *testing.T) {
	tests := []struct {
		name       string
		hooks      *fakeHooks
		wantStatus int
		wantBody   string
	}{
		{
			name:       "reply body is returned as json",
			hooks:      &fakeHooks{reply: hookview.ReplyView{Body: []byte(`{"decision":"allow"}`)}},
			wantStatus: http.StatusOK,
			wantBody:   `{"decision":"allow"}`,
		},
		{
			name:       "no reply is an empty 200",
			hooks:      &fakeHooks{},
			wantStatus: http.StatusOK,
		},
		{
			name:       "a held ask waits and returns its answer",
			hooks:      &fakeHooks{reply: hookview.ReplyView{Held: givenAnswer{stdout: []byte(`{"ok":true}`)}}},
			wantStatus: http.StatusOK,
			wantBody:   `{"ok":true}`,
		},
		{
			name:       "a held ask answered with nothing is an empty 200",
			hooks:      &fakeHooks{reply: hookview.ReplyView{Held: givenAnswer{}}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "a failed wait is an error",
			hooks:      &fakeHooks{reply: hookview.ReplyView{Held: givenAnswer{err: errBoom}}},
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"success":false,"error":"boom","code":"internal"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(&fakeMCP{}, tc.hooks)

			rec := send(t, router, http.MethodPost, hookURL, `{}`, map[string]string{"X-Crowbar-Runner-Token": "tok"})

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.Equal(t, tc.wantBody, rec.Body.String())
		})
	}
}

func TestServeHook_PassesTheRequestToAccess(t *testing.T) {
	hooks := &fakeHooks{}
	router := newRouter(&fakeMCP{}, hooks)

	send(t, router, http.MethodPost, hookURL, `{"x":1}`, map[string]string{"X-Crowbar-Runner-Token": "tok"})

	require.Len(t, hooks.got, 1)
	got := hooks.got[0]
	assert.Equal(t, "tok", got.Token)
	assert.Equal(t, "r1", got.RunnerID)
	assert.Equal(t, "claude", got.Provider)
	assert.Equal(t, "Stop", got.Event)
	assert.Equal(t, `{"x":1}`, string(got.Body))
}

func TestServeHook_MissingTokenNeverReachesAccess(t *testing.T) {
	hooks := &fakeHooks{}
	router := newRouter(&fakeMCP{}, hooks)

	rec := send(t, router, http.MethodPost, hookURL, `{}`, nil)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, []hookview.Request(nil), hooks.got)
}

type blockingAnswer struct {
	entered chan struct{}
}

func (b blockingAnswer) Await(
	ctx context.Context,
) (
	[]byte,
	error,
) {
	close(b.entered)
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestServeHook_HeldHookEndsWithTheClient(t *testing.T) {
	answers := blockingAnswer{entered: make(chan struct{})}
	router := newRouter(&fakeMCP{}, &fakeHooks{reply: hookview.ReplyView{Held: answers}})
	ctx, cancel := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, hookURL, strings.NewReader(`{}`))
	req.Header.Set("X-Crowbar-Runner-Token", "tok")
	rec := httptest.NewRecorder()
	done := make(chan struct{})

	go func() {
		defer close(done)
		router.ServeHTTP(rec, req)
	}()
	<-answers.entered
	cancel()
	<-done

	assert.Empty(t, rec.Body.String())
}
